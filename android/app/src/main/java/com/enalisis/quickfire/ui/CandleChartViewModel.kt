package com.enalisis.quickfire.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.enalisis.quickfire.network.DeltaWebSocket
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.*
import kotlinx.coroutines.launch

class CandleChartViewModel : ViewModel() {
    
    private val webSocket = DeltaWebSocket()
    
    private val _candles = MutableStateFlow<List<Candle>>(emptyList())
    val candles: StateFlow<List<Candle>> = _candles.asStateFlow()
    
    private val _selectedTimeframe = MutableStateFlow("5m")
    val selectedTimeframe: StateFlow<String> = _selectedTimeframe.asStateFlow()
    
    private var candleJob: Job? = null
    
    init {
        startWebSocket()
    }
    
    private fun startWebSocket() {
        viewModelScope.launch {
            webSocket.connect("BTCUSD", _selectedTimeframe.value)
            
            webSocket.candleData.collect { candleData ->
                val newCandle = Candle(
                    timestamp = candleData.timestamp,
                    open = candleData.open,
                    high = candleData.high,
                    low = candleData.low,
                    close = candleData.close,
                    volume = candleData.volume
                )
                
                // Update candles list
                _candles.update { currentCandles ->
                    if (currentCandles.isNotEmpty() && 
                        currentCandles.last().timestamp == newCandle.timestamp) {
                        // Replace last candle if same timestamp
                        currentCandles.dropLast(1) + newCandle
                    } else {
                        // Add new candle
                        (currentCandles + newCandle).takeLast(200)  // Keep max 200 candles
                    }
                }
            }
        }
    }
    
    fun setTimeframe(timeframe: String) {
        _selectedTimeframe.value = timeframe
        // Reconnect with new timeframe
        webSocket.disconnect()
        startWebSocket()
    }
    
    override fun onCleared() {
        super.onCleared()
        webSocket.disconnect()
    }
}
