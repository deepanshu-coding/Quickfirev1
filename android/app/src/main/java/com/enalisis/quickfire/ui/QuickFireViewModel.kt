package com.enalisis.quickfire.ui

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import com.enalisis.quickfire.network.ActivityEntry
import com.enalisis.quickfire.network.BackendRepository
import com.enalisis.quickfire.network.FireResult
import com.enalisis.quickfire.network.QuickSettings
import com.enalisis.quickfire.network.Settings
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch

data class QuickFireUiState(
    val backendUrl: String = "",
    val connected: Boolean = false,
    val symbol: String = "",
    val dryRun: Boolean = true,

    val settings: QuickSettings = QuickSettings(),
    val settingsEditable: Boolean = false,
    val settingsSaving: Boolean = false,
    val settingsMessage: String? = null,
    val settingsMessageIsError: Boolean = false,

    val entryPrice: String = "",
    val firing: Boolean = false,
    val lastResult: FireResult? = null,
    val fireError: String? = null,

    val activity: List<ActivityEntry> = emptyList()
)

class QuickFireViewModel(application: Application) : AndroidViewModel(application) {

    private val settingsStore = Settings(application)
    private val repo = BackendRepository(settingsStore.getBackendUrl())

    private val _uiState = MutableStateFlow(QuickFireUiState(backendUrl = settingsStore.getBackendUrl()))
    val uiState: StateFlow<QuickFireUiState> = _uiState.asStateFlow()

    init {
        refreshHealth()
        loadSettings()
        loadActivity()
    }

    fun refreshHealth() {
        viewModelScope.launch {
            runCatching { repo.getHealth() }
                .onSuccess {
                    _uiState.value = _uiState.value.copy(
                        connected = true, symbol = it.symbol, dryRun = it.dry_run
                    )
                }
                .onFailure {
                    _uiState.value = _uiState.value.copy(connected = false)
                }
        }
    }

    fun loadSettings() {
        viewModelScope.launch {
            runCatching { repo.getSettings() }
                .onSuccess { _uiState.value = _uiState.value.copy(settings = it) }
        }
    }

    fun loadActivity() {
        viewModelScope.launch {
            runCatching { repo.getActivity() }
                .onSuccess { _uiState.value = _uiState.value.copy(activity = it) }
        }
    }

    fun setSettingsEditable(editable: Boolean) {
        _uiState.value = _uiState.value.copy(settingsEditable = editable, settingsMessage = null)
    }

    fun updateDraftSettings(update: (QuickSettings) -> QuickSettings) {
        _uiState.value = _uiState.value.copy(settings = update(_uiState.value.settings))
    }

    fun saveSettings() {
        val current = _uiState.value.settings
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(settingsSaving = true, settingsMessage = null)
            runCatching { repo.saveSettings(current) }
                .onSuccess {
                    _uiState.value = _uiState.value.copy(
                        settings = it,
                        settingsSaving = false,
                        settingsEditable = false,
                        settingsMessage = "Saved",
                        settingsMessageIsError = false
                    )
                    loadActivity()
                }
                .onFailure {
                    _uiState.value = _uiState.value.copy(
                        settingsSaving = false,
                        settingsMessage = it.message ?: "Save failed",
                        settingsMessageIsError = true
                    )
                }
        }
    }

    fun updateEntryPrice(value: String) {
        _uiState.value = _uiState.value.copy(entryPrice = value)
    }

    fun fire(side: String) {
        val entry = _uiState.value.entryPrice.toDoubleOrNull()
        if (entry == null || entry <= 0) {
            _uiState.value = _uiState.value.copy(fireError = "Enter an entry price first", lastResult = null)
            return
        }
        viewModelScope.launch {
            _uiState.value = _uiState.value.copy(firing = true, fireError = null)
            runCatching { repo.fire(side, entry) }
                .onSuccess {
                    _uiState.value = _uiState.value.copy(firing = false, lastResult = it, fireError = null)
                    loadActivity()
                }
                .onFailure {
                    _uiState.value = _uiState.value.copy(
                        firing = false, lastResult = null, fireError = it.message ?: "Fire failed"
                    )
                }
        }
    }

    fun updateBackendUrl(url: String) {
        settingsStore.setBackendUrl(url)
        repo.updateBaseUrl(url)
        _uiState.value = _uiState.value.copy(backendUrl = url, connected = false)
        refreshHealth()
        loadSettings()
        loadActivity()
    }
}
