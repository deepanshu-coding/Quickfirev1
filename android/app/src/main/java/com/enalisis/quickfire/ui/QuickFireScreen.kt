package com.enalisis.quickfire.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.ShowChart
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import com.enalisis.quickfire.network.ActivityEntry
import com.enalisis.quickfire.network.QuickSettings
import com.enalisis.quickfire.ui.theme.Brand
import kotlin.math.roundToInt

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun QuickFireApp(
    viewModel: QuickFireViewModel = viewModel(),
    onShowChart: () -> Unit = {}
) {
    val state by viewModel.uiState.collectAsState()
    var showUrlDialog by remember { mutableStateOf(false) }

    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text("QuickFire", fontWeight = FontWeight.Bold) },
                actions = {
                    StatusBadges(symbol = state.symbol, connected = state.connected, dryRun = state.dryRun)
                    IconButton(onClick = onShowChart) {
                        Icon(Icons.Filled.ShowChart, contentDescription = "Chart")
                    }
                    IconButton(onClick = { showUrlDialog = true }) {
                        Icon(Icons.Filled.Settings, contentDescription = "Backend URL")
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = Brand.Black,
                    titleContentColor = Brand.TextPrimary,
                    actionIconContentColor = Brand.TextPrimary
                )
            )
        },
        containerColor = Brand.Black
    ) { padding ->
        Column(
            modifier = Modifier
                .padding(padding)
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            SettingsCard(state = state, viewModel = viewModel)
            QuickFireCard(state = state, viewModel = viewModel)
            ActivityCard(activity = state.activity)
        }
    }

    if (showUrlDialog) {
        BackendUrlDialog(
            currentUrl = state.backendUrl,
            onDismiss = { showUrlDialog = false },
            onSave = {
                viewModel.updateBackendUrl(it)
                showUrlDialog = false
            }
        )
    }
}

@Composable
private fun StatusBadges(symbol: String, connected: Boolean, dryRun: Boolean) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        if (symbol.isNotEmpty()) {
            Tag(text = symbol, color = Brand.BlueBright)
        }
        Tag(
            text = if (!connected) "OFFLINE" else if (dryRun) "DRY RUN" else "LIVE",
            color = if (!connected) Brand.TextDim else if (dryRun) Color(0xFFD9B31C) else Brand.RedBright
        )
        Spacer(Modifier.width(4.dp))
    }
}

@Composable
private fun Tag(text: String, color: Color) {
    Surface(
        color = color.copy(alpha = 0.14f),
        contentColor = color,
        shape = RoundedCornerShape(999.dp),
        border = androidx.compose.foundation.BorderStroke(1.dp, color.copy(alpha = 0.5f))
    ) {
        Text(
            text,
            style = MaterialTheme.typography.labelSmall,
            modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp)
        )
    }
}

@Composable
private fun CardShell(title: String, headerAction: (@Composable () -> Unit)? = null, content: @Composable ColumnScope.() -> Unit) {
    Surface(
        color = Brand.Surface,
        shape = RoundedCornerShape(12.dp),
        border = androidx.compose.foundation.BorderStroke(1.dp, Brand.Border)
    ) {
        Column(Modifier.padding(18.dp)) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    title.uppercase(),
                    style = MaterialTheme.typography.titleSmall,
                    color = Brand.TextDim
                )
                headerAction?.invoke()
            }
            Spacer(Modifier.height(12.dp))
            content()
        }
    }
}

@Composable
private fun SettingsCard(state: QuickFireUiState, viewModel: QuickFireViewModel) {
    val s = state.settings
    CardShell(
        title = "Settings",
        headerAction = {
            TextButton(onClick = { viewModel.setSettingsEditable(!state.settingsEditable) }) {
                Text(if (state.settingsEditable) "Lock" else "Edit", color = Brand.BlueBright)
            }
        }
    ) {
        val editable = state.settingsEditable
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
            NumberField(
                label = "Lot",
                value = s.lots.toString(),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(lots = v.toIntOrNull() ?: it.lots) }
                }
            )
            NumberField(
                label = "Leverage",
                value = s.leverage.toString(),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(leverage = v.toIntOrNull() ?: it.leverage) }
                }
            )
        }
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
            NumberField(
                label = "TP Distance",
                value = formatNum(s.tp_points),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(tp_points = v.toDoubleOrNull() ?: it.tp_points) }
                }
            )
            NumberField(
                label = "SL Buffer",
                value = formatNum(s.sr_buffer),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(sr_buffer = v.toDoubleOrNull() ?: it.sr_buffer) }
                }
            )
        }
        Spacer(Modifier.height(10.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
            NumberField(
                label = "Support",
                value = formatNum(s.support),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(support = v.toDoubleOrNull() ?: it.support) }
                }
            )
            NumberField(
                label = "Resistance",
                value = formatNum(s.resistance),
                enabled = editable,
                modifier = Modifier.weight(1f),
                onValueChange = { v ->
                    viewModel.updateDraftSettings { it.copy(resistance = v.toDoubleOrNull() ?: it.resistance) }
                }
            )
        }

        if (editable) {
            Spacer(Modifier.height(14.dp))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Button(
                    onClick = { viewModel.saveSettings() },
                    enabled = !state.settingsSaving,
                    colors = ButtonDefaults.buttonColors(containerColor = Brand.Blue)
                ) {
                    Text(if (state.settingsSaving) "Saving…" else "Save Settings")
                }
                state.settingsMessage?.let {
                    Text(it, color = if (state.settingsMessageIsError) Brand.RedBright else Brand.GreenBright, style = MaterialTheme.typography.bodySmall)
                }
            }
        }
    }
}

@Composable
private fun QuickFireCard(state: QuickFireUiState, viewModel: QuickFireViewModel) {
    val s = state.settings
    val entry = state.entryPrice.toDoubleOrNull()

    CardShell(title = "Quick Fire") {
        NumberField(
            label = "Entry Price",
            value = state.entryPrice,
            enabled = true,
            large = true,
            modifier = Modifier.fillMaxWidth(),
            onValueChange = viewModel::updateEntryPrice
        )

        if (entry != null && entry > 0) {
            Spacer(Modifier.height(10.dp))
            val tpBuy = entry + s.tp_points
            val slBuy = s.support - s.sr_buffer
            val tpSell = entry - s.tp_points
            val slSell = s.resistance + s.sr_buffer
            Text(
                "BUY  → TP ${formatNum(tpBuy)}  ·  SL ${formatNum(slBuy)}\n" +
                    "SELL → TP ${formatNum(tpSell)}  ·  SL ${formatNum(slSell)}",
                style = MaterialTheme.typography.bodySmall,
                color = Brand.TextDim
            )
        }

        Spacer(Modifier.height(16.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.fillMaxWidth()) {
            Button(
                onClick = { viewModel.fire("buy") },
                enabled = !state.firing,
                modifier = Modifier.weight(1f).height(64.dp),
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(containerColor = Brand.Green)
            ) {
                Text("BUY", style = MaterialTheme.typography.labelLarge, color = Color.White)
            }
            Button(
                onClick = { viewModel.fire("sell") },
                enabled = !state.firing,
                modifier = Modifier.weight(1f).height(64.dp),
                shape = RoundedCornerShape(10.dp),
                colors = ButtonDefaults.buttonColors(containerColor = Brand.Red)
            ) {
                Text("SELL", style = MaterialTheme.typography.labelLarge, color = Color.White)
            }
        }

        state.lastResult?.let { r ->
            Spacer(Modifier.height(14.dp))
            Text(
                "${r.side.uppercase()} ${if (r.dry_run) "(dry run) " else ""}entry ${formatNum(r.entry)} · " +
                    "TP ${formatNum(r.tp)} · SL ${formatNum(r.sl)} · size ${r.size} · " +
                    "${(r.latency_ms * 100).roundToInt() / 100.0}ms",
                color = Brand.GreenBright,
                style = MaterialTheme.typography.bodySmall
            )
        }
        state.fireError?.let {
            Spacer(Modifier.height(14.dp))
            Text(it, color = Brand.RedBright, style = MaterialTheme.typography.bodySmall)
        }
    }
}

@Composable
private fun ActivityCard(activity: List<ActivityEntry>) {
    CardShell(title = "Activity") {
        if (activity.isEmpty()) {
            Text("No activity yet", color = Brand.TextDim, style = MaterialTheme.typography.bodySmall)
        } else {
            LazyColumn(
                modifier = Modifier.heightIn(max = 260.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp)
            ) {
                items(activity.take(40)) { entry ->
                    val color = when (entry.level) {
                        "order" -> Brand.BlueBright
                        "error" -> Brand.RedBright
                        else -> Brand.TextDim
                    }
                    Surface(
                        color = Brand.SurfaceAlt,
                        shape = RoundedCornerShape(6.dp)
                    ) {
                        Text(
                            entry.message,
                            color = color,
                            style = MaterialTheme.typography.bodySmall,
                            modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp)
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun NumberField(
    label: String,
    value: String,
    enabled: Boolean,
    modifier: Modifier = Modifier,
    large: Boolean = false,
    onValueChange: (String) -> Unit
) {
    Column(modifier) {
        Text(label, style = MaterialTheme.typography.labelSmall, color = Brand.TextDim)
        Spacer(Modifier.height(4.dp))
        OutlinedTextField(
            value = value,
            onValueChange = onValueChange,
            enabled = enabled,
            singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
            textStyle = if (large) MaterialTheme.typography.titleLarge else MaterialTheme.typography.titleMedium,
            colors = OutlinedTextFieldDefaults.colors(
                focusedContainerColor = Brand.SurfaceAlt,
                unfocusedContainerColor = Brand.SurfaceAlt,
                disabledContainerColor = Brand.SurfaceAlt,
                focusedBorderColor = Brand.Blue,
                unfocusedBorderColor = Brand.Border,
                disabledBorderColor = Brand.Border,
                focusedTextColor = Brand.TextPrimary,
                unfocusedTextColor = Brand.TextPrimary,
                disabledTextColor = Brand.TextPrimary
            ),
            modifier = Modifier.fillMaxWidth()
        )
    }
}

@Composable
private fun BackendUrlDialog(currentUrl: String, onDismiss: () -> Unit, onSave: (String) -> Unit) {
    var url by remember { mutableStateOf(currentUrl) }
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Brand.Surface,
        title = { Text("Backend URL", color = Brand.TextPrimary) },
        text = {
            OutlinedTextField(
                value = url,
                onValueChange = { url = it },
                singleLine = true,
                label = { Text("http://<pc-lan-ip>:8080") },
                colors = OutlinedTextFieldDefaults.colors(
                    focusedBorderColor = Brand.Blue,
                    unfocusedBorderColor = Brand.Border,
                    focusedTextColor = Brand.TextPrimary,
                    unfocusedTextColor = Brand.TextPrimary
                )
            )
        },
        confirmButton = {
            TextButton(onClick = { onSave(url.trim()) }) { Text("Save", color = Brand.BlueBright) }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text("Cancel", color = Brand.TextDim) }
        }
    )
}

private fun formatNum(v: Double): String {
    return if (v == v.roundToInt().toDouble()) v.roundToInt().toString() else String.format("%.2f", v)
}
