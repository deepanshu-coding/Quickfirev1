package com.enalisis.quickfire.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.background
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.enalisis.quickfire.network.DeltaWebSocket
import kotlinx.coroutines.launch
import kotlin.math.abs
import kotlin.math.min
import kotlin.math.max

data class Candle(
    val timestamp: Long,
    val open: Double,
    val high: Double,
    val low: Double,
    val close: Double,
    val volume: Double
)

@Composable
fun CandleChartScreen(
    modifier: Modifier = Modifier,
    viewModel: CandleChartViewModel = viewModel()
) {
    val candles by viewModel.candles.collectAsState()
    val selectedTimeframe by viewModel.selectedTimeframe.collectAsState()
    
    var zoom by remember { mutableFloatStateOf(1f) }
    var panOffset by remember { mutableFloatStateOf(0f) }
    
    Column(
        modifier = modifier
            .fillMaxSize()
            .background(Color(0xFF0A0A0A))
            .padding(16.dp)
    ) {
        // Timeframe selector
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceEvenly
        ) {
            listOf("1m", "5m", "15m", "30m", "45m").forEach { tf ->
                Button(
                    onClick = { viewModel.setTimeframe(tf) },
                    colors = ButtonDefaults.buttonColors(
                        containerColor = if (selectedTimeframe == tf) 
                            Color(0xFF0F62FE) else Color(0xFF1C1C1C)
                    ),
                    modifier = Modifier.height(36.dp)
                ) {
                    Text(tf, color = Color.White, fontSize = androidx.compose.ui.unit.sp(12f))
                }
            }
        }
        
        Spacer(Modifier.height(16.dp))
        
        // Chart Canvas
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .weight(1f)
                .background(Color(0xFF141414))
                .pointerInput(Unit) {
                    detectTransformGestures { _, pan, gestureZoom, _ ->
                        zoom = (zoom * gestureZoom).coerceIn(0.5f, 5f)
                        panOffset += pan.x
                    }
                }
        ) {
            CandlestickChart(
                candles = candles,
                zoom = zoom,
                panOffset = panOffset
            )
        }
        
        Spacer(Modifier.height(16.dp))
        
        // Current price display
        if (candles.isNotEmpty()) {
            val currentCandle = candles.last()
            Text(
                "Current Price: $%.2f".format(currentCandle.close),
                color = if (currentCandle.close > currentCandle.open) 
                    Color(0xFF22B357) else Color(0xFFEF4452),
                style = MaterialTheme.typography.headlineMedium,
                modifier = Modifier.align(Alignment.CenterHorizontally)
            )
        }
    }
}

@Composable
fun CandlestickChart(
    candles: List<Candle>,
    zoom: Float,
    panOffset: Float
) {
    Canvas(modifier = Modifier.fillMaxSize()) {
        if (candles.isEmpty()) return@Canvas
        
        val chartWidth = size.width
        val chartHeight = size.height
        
        // Calculate visible candles based on zoom
        val visibleCount = (candles.size / zoom).toInt().coerceAtLeast(10)
        val startIndex = (candles.size - visibleCount + panOffset.toInt()).coerceIn(0, max(0, candles.size - visibleCount))
        val visibleCandles = candles.subList(
            startIndex,
            min(candles.size, startIndex + visibleCount)
        )
        
        // Calculate price range
        var minPrice = Double.MAX_VALUE
        var maxPrice = Double.MIN_VALUE
        visibleCandles.forEach { candle ->
            minPrice = min(minPrice, candle.low)
            maxPrice = max(maxPrice, candle.high)
        }
        val priceRange = maxPrice - minPrice
        if (priceRange == 0.0) return@Canvas
        
        // Chart dimensions
        val paddingTop = 20f
        val paddingBottom = 40f
        val chartHeightAvailable = chartHeight - paddingTop - paddingBottom
        
        // Candle width
        val candleWidth = (chartWidth / visibleCandles.size) * 0.7f
        val candleSpacing = candleWidth * 1.3f
        
        visibleCandles.forEachIndexed { index, candle ->
            val x = index * candleSpacing + candleSpacing / 2
            
            // Calculate y positions
            val openY = paddingTop + ((maxPrice - candle.open) / priceRange) * chartHeightAvailable
            val closeY = paddingTop + ((maxPrice - candle.close) / priceRange) * chartHeightAvailable
            val highY = paddingTop + ((maxPrice - candle.high) / priceRange) * chartHeightAvailable
            val lowY = paddingTop + ((maxPrice - candle.low) / priceRange) * chartHeightAvailable
            
            // Draw candle
            val isGreen = candle.close > candle.open
            val candleColor = if (isGreen) Color(0xFF22B357) else Color(0xFFEF4452)
            
            // Draw body
            drawRect(
                color = candleColor,
                topLeft = Offset(x - candleWidth / 2, min(openY, closeY)),
                size = androidx.compose.ui.geometry.Size(
                    width = candleWidth,
                    height = abs(openY - closeY).coerceAtLeast(1f)
                )
            )
            
            // Draw wick
            drawLine(
                color = candleColor,
                start = Offset(x, highY),
                end = Offset(x, lowY),
                strokeWidth = 2f
            )
        }
        
        // Draw grid lines
        for (i in 0..5) {
            val y = paddingTop + (i * chartHeightAvailable / 5)
            drawLine(
                color = Color(0xFF2A2A2A),
                start = Offset(0f, y),
                end = Offset(chartWidth, y),
                strokeWidth = 1f
            )
        }
    }
}
