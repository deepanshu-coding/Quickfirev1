package com.enalisis.quickfire

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.enalisis.quickfire.ui.CandleChartScreen
import com.enalisis.quickfire.ui.QuickFireApp
import com.enalisis.quickfire.ui.theme.QuickFireTheme

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            QuickFireTheme {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background
                ) {
                    var showChart by remember { mutableStateOf(false) }
                    
                    if (showChart) {
                        Scaffold(
                            topBar = {
                                TopAppBar(
                                    title = { Text("Candle Chart") },
                                    navigationIcon = {
                                        IconButton(onClick = { showChart = false }) {
                                            Icon(Icons.Filled.ArrowBack, contentDescription = "Back")
                                        }
                                    },
                                    colors = TopAppBarDefaults.topAppBarColors(
                                        containerColor = androidx.compose.ui.graphics.Color(0xFF0A0A0A),
                                        titleContentColor = androidx.compose.ui.graphics.Color(0xFFF4F4F4)
                                    )
                                )
                            },
                            containerColor = androidx.compose.ui.graphics.Color(0xFF0A0A0A)
                        ) { padding ->
                            CandleChartScreen(
                                modifier = Modifier.padding(padding)
                            )
                        }
                    } else {
                        QuickFireApp(
                            onShowChart = { showChart = true }
                        )
                    }
                }
            }
        }
    }
}
