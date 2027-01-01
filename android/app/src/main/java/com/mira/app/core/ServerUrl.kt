package com.mira.app.core

import java.net.URI

/** Normalises what the user types into a canonical `http(s)://host:port` origin. */
object ServerUrl {
    const val DEFAULT_PORT = 8686

    fun normalize(raw: String): String? {
        var s = raw.trim()
        if (s.isEmpty() || s.any { it.isWhitespace() }) return null
        val sep = s.indexOf("://")
        if (sep >= 0) {
            val scheme = s.substring(0, sep).lowercase()
            if (scheme != "http" && scheme != "https") return null
        } else {
            s = "http://$s"
        }
        val uri = try {
            URI(s)
        } catch (_: Exception) {
            return null
        }
        val scheme = uri.scheme?.lowercase() ?: return null
        if (scheme != "http" && scheme != "https") return null
        val host = uri.host?.lowercase()?.takeIf { it.isNotBlank() } ?: return null
        val port = when {
            uri.port in 1..65535 -> uri.port
            scheme == "https" -> 443
            else -> DEFAULT_PORT
        }
        val hostPart = if (host.contains(':')) "[$host]" else host
        return "$scheme://$hostPart:$port"
    }

    /** `http://192.168.1.10:8686` -> `192.168.1.10:8686` for display. */
    fun display(url: String): String =
        url.removePrefix("http://").removePrefix("https://").trimEnd('/')

    /** True when [target] lives on the same origin as [server] (any path). */
    fun sameOrigin(target: String, server: String): Boolean =
        target == server || target.startsWith("$server/") || target.startsWith("$server?") || target.startsWith("$server#")
}
