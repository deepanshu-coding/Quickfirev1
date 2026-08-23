package com.enalisis.quickfire.network

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import okhttp3.*
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

class DeltaWebSocket(
    private val client: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .build()
) {
    private var webSocket: WebSocket? = null
    private val _candleData = MutableSharedFlow<CandleData>(extraBufferCapacity = 100)
    val candleData: SharedFlow<CandleData> = _candleData.asSharedFlow()

    data class CandleData(
        val symbol: String,
        val resolution: String,
        val timestamp: Long,
        val open: Double,
        val high: Double,
        val low: Double,
        val close: Double,
        val volume: Double
    )

    fun connect(symbol: String = "BTCUSD", resolution: String = "5m") {
        // CRITICAL FIX: Correct URL is wss://production-esocket.delta.exchange
        val request = Request.Builder()
            .url("wss://production-esocket.delta.exchange")
            .build()

        webSocket = client.newWebSocket(request, object : WebSocketListener() {
            override fun onOpen(webSocket: WebSocket, response: Response) {
                super.onOpen(webSocket, response)
                subscribeToCandles(symbol, resolution)
            }

            override fun onMessage(webSocket: WebSocket, text: String) {
                super.onMessage(webSocket, text)
                parseCandleMessage(text)
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                super.onFailure(webSocket, t, response)
                // Add reconnection logic here if needed
            }
        })
    }

    private fun subscribeToCandles(symbol: String, resolution: String) {
        //  CRITICAL FIX: Correct message format with "payload"
        val subscribeMessage = JSONObject().apply {
            put("type", "subscribe")
            put("payload", JSONObject().apply {
                put("channels", JSONArray().put(
                    JSONObject().apply {
                        put("name", "v2/candles")
                        put("symbols", JSONArray().put(symbol))
                        put("resolution", resolution)
                    }
                ))
            })
        }
        webSocket?.send(subscribeMessage.toString())
    }

    private fun parseCandleMessage(text: String) {
        try {
            val json = JSONObject(text)
            //  CRITICAL FIX: Check for "type" == "v2/candles" not just "candle"
            if (json.optString("type") == "v2/candles") {
                val data = json.getJSONObject("data")
                val candle = CandleData(
                    symbol = data.optString("symbol"),
                    resolution = data.optString("resolution"),
                    timestamp = data.optLong("timestamp"),
                    open = data.optDouble("open"),
                    high = data.optDouble("high"),
                    low = data.optDouble("low"),
                    close = data.optDouble("close"),
                    volume = data.optDouble("volume")
                )
                _candleData.tryEmit(candle)
            }
        } catch (e: Exception) {
            // Parse error
        }
    }

    fun disconnect() {
        webSocket?.close(1000, "Client disconnect")
        webSocket = null
    }
}
