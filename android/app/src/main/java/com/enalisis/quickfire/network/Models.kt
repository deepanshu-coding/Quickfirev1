package com.enalisis.quickfire.network

import kotlinx.serialization.Serializable

@Serializable
data class QuickSettings(
    val lots: Int = 1,
    val leverage: Int = 10,
    val tp_points: Double = 0.0,
    val sr_buffer: Double = 0.0,
    val support: Double = 0.0,
    val resistance: Double = 0.0
)

@Serializable
data class FireRequest(
    val side: String,
    val entry_price: Double
)

@Serializable
data class FireResult(
    val side: String = "",
    val entry: Double = 0.0,
    val tp: Double = 0.0,
    val sl: Double = 0.0,
    val size: Int = 0,
    val order_id: Long = 0,
    val state: String = "",
    val latency_ms: Double = 0.0,
    val dry_run: Boolean = false
)

@Serializable
data class ActivityEntry(
    val time: String = "",
    val level: String = "info",
    val message: String = ""
)

@Serializable
data class HealthResponse(
    val status: String = "",
    val dry_run: Boolean = false,
    val symbol: String = ""
)

@Serializable
data class ApiErrorBody(val error: String = "")
