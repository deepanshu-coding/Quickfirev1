package com.enalisis.quickfire.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.enalisis.quickfire.network.DeltaWebSocket
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.*
import kotlinx.coroutines.launch
import android.util.Log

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
            Log.d("CandleChartViewModel", "Connecting WebSocket...")
            webSocket.connect("BTCUSD", _selectedTimeframe.value)
            
            webSocket.candleData.collect { candleData ->
                Log.d("CandleChartViewModel", "Received candle: ${candleData.close}")
                val newCandle = Candle(
                    timestamp = candleData.timestamp,
                    open = candleData.open,
                    high = candleData.high,
                    low = candleData.low,
                    close = candleData.close,
                    volume = candleData.volume
                )
                
                _candles.update { currentCandles ->
                    if (currentCandles.isNotEmpty() && 
                        currentCandles.last().timestamp == newCandle.timestamp) {
                        currentCandles.dropLast(1) + newCandle
                    } else {
                        (currentCandles + newCandle).takeLast(200)
                    }
                }
                Log.d("CandleChartViewModel", "Candles count: ${_candles.value.size}")
            }
        }
    }
    
    fun setTimeframe(timeframe: String) {
        _selectedTimeframe.value = timeframe
        webSocket.disconnect()
        startWebSocket()
    }
    
    override fun onCleared() {
        super.onCleared()
        webSocket.disconnect()
    }
}
