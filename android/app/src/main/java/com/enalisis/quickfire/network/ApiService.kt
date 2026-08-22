package com.enalisis.quickfire.network

import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST

interface ApiService {
    @GET("api/health")
    suspend fun getHealth(): HealthResponse

    @GET("api/quick/settings")
    suspend fun getSettings(): QuickSettings

    @POST("api/quick/settings")
    suspend fun saveSettings(@Body settings: QuickSettings): QuickSettings

    @POST("api/quick/fire")
    suspend fun fire(@Body request: FireRequest): FireResult

    @GET("api/activity")
    suspend fun getActivity(): List<ActivityEntry>
}
