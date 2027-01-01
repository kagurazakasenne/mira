package com.mira.app.core

import android.content.Context
import org.json.JSONArray
import org.json.JSONObject

data class SavedServer(val url: String, val name: String)

/** Small SharedPreferences wrapper: last server, recent servers, last theme. */
class Prefs(context: Context) {
    private val sp = context.applicationContext.getSharedPreferences("mira", Context.MODE_PRIVATE)

    var serverUrl: String?
        get() = sp.getString(KEY_URL, null)
        set(value) {
            sp.edit().putString(KEY_URL, value).apply()
        }

    var serverName: String?
        get() = sp.getString(KEY_NAME, null)
        set(value) {
            sp.edit().putString(KEY_NAME, value).apply()
        }

    var lastTheme: String?
        get() = sp.getString(KEY_THEME, null)
        set(value) {
            sp.edit().putString(KEY_THEME, value).apply()
        }

    fun history(): List<SavedServer> = try {
        val arr = JSONArray(sp.getString(KEY_HISTORY, "[]"))
        (0 until arr.length()).mapNotNull { i ->
            val o = arr.optJSONObject(i) ?: return@mapNotNull null
            val url = o.optString("url")
            if (url.isBlank()) null else SavedServer(url, o.optString("name", ""))
        }
    } catch (_: Exception) {
        emptyList()
    }

    fun remember(url: String, name: String) {
        val next = (listOf(SavedServer(url, name)) + history().filter { it.url != url }).take(MAX_HISTORY)
        val arr = JSONArray()
        next.forEach { arr.put(JSONObject().put("url", it.url).put("name", it.name)) }
        sp.edit().putString(KEY_HISTORY, arr.toString()).apply()
    }

    fun forget(url: String) {
        val next = history().filter { it.url != url }
        val arr = JSONArray()
        next.forEach { arr.put(JSONObject().put("url", it.url).put("name", it.name)) }
        sp.edit().putString(KEY_HISTORY, arr.toString()).apply()
    }

    companion object {
        private const val KEY_URL = "server_url"
        private const val KEY_NAME = "server_name"
        private const val KEY_THEME = "last_theme"
        private const val KEY_HISTORY = "server_history"
        private const val MAX_HISTORY = 4
    }
}
