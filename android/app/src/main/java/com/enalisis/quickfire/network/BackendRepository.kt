package com.enalisis.quickfire.network

import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.HttpException
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit

/**
 * Talks to the QuickFire Go backend the user runs on localhost / their
 * LAN. Every call is a plain one-shot REST request — there is no
 * streaming state here, the hot path is a single POST to /api/quick/fire.
 */
class BackendRepository(private var baseUrl: String) {

    private val json = Json {
        ignoreUnknownKeys = true
        explicitNulls = false
        coerceInputValues = true
    }

    private val okHttp = OkHttpClient.Builder()
        .connectTimeout(4, TimeUnit.SECONDS)
        .readTimeout(8, TimeUnit.SECONDS)
        .writeTimeout(8, TimeUnit.SECONDS)
        .build()

    private var retrofit: Retrofit = buildRetrofit(baseUrl)
    private var api: ApiService = retrofit.create(ApiService::class.java)

    private fun buildRetrofit(url: String): Retrofit {
        val normalized = if (url.endsWith("/")) url else "$url/"
        return Retrofit.Builder()
            .baseUrl(normalized)
            .client(okHttp)
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
    }

    /** Call this whenever the user changes the backend URL in Settings. */
    fun updateBaseUrl(url: String) {
        baseUrl = url
        retrofit = buildRetrofit(url)
        api = retrofit.create(ApiService::class.java)
    }

    fun currentBaseUrl(): String = baseUrl

    suspend fun getHealth(): HealthResponse = api.getHealth()
    suspend fun getSettings(): QuickSettings = api.getSettings()
    suspend fun getActivity(): List<ActivityEntry> = api.getActivity()

    suspend fun saveSettings(settings: QuickSettings): QuickSettings =
        wrapErrors { api.saveSettings(settings) }

    suspend fun fire(side: String, entryPrice: Double): FireResult =
        wrapErrors { api.fire(FireRequest(side, entryPrice)) }

    /** Retrofit throws HttpException on non-2xx; unwrap the backend's
     *  {"error": "..."} body so the UI can show a human message. */
    private suspend inline fun <T> wrapErrors(crossinline block: suspend () -> T): T {
        try {
            return block()
        } catch (e: HttpException) {
            val raw = e.response()?.errorBody()?.string()
            val message = raw?.let {
                runCatching { json.decodeFromString(ApiErrorBody.serializer(), it).error }
                    .getOrNull()
            }
            throw RuntimeException(message ?: e.message() ?: "Request failed")
        }
    }
}
