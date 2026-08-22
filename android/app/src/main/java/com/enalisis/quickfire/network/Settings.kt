package com.enalisis.quickfire.network

import android.content.Context

class Settings(context: Context) {
    private val prefs = context.getSharedPreferences("quickfire_settings", Context.MODE_PRIVATE)

    fun getBackendUrl(): String =
        prefs.getString(KEY_BACKEND_URL, DEFAULT_URL) ?: DEFAULT_URL

    fun setBackendUrl(url: String) {
        prefs.edit().putString(KEY_BACKEND_URL, url).apply()
    }

    companion object {
        private const val KEY_BACKEND_URL = "backend_url"
        // 10.0.2.2 is how the Android emulator reaches the host machine's
        // localhost. A real device should use the PC's LAN IP instead,
        // e.g. http://192.168.1.42:8080
        const val DEFAULT_URL = "http://10.0.2.2:8080"
    }
}
