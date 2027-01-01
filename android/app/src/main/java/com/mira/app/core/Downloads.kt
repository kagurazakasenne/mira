package com.mira.app.core

import java.net.URLDecoder

/** Filename helpers for original-file downloads (no Android dependencies, unit-tested). */
object Downloads {
    private val STAR = Regex("filename\\*\\s*=\\s*([^']*)''([^;]+)", RegexOption.IGNORE_CASE)
    private val PLAIN = Regex("filename\\s*=\\s*\"?([^\";]+)\"?", RegexOption.IGNORE_CASE)

    /**
     * Mira sends `Content-Disposition: attachment; filename*=UTF-8''%E5%8E%9F...`.
     * Decode that form first, fall back to a plain `filename=`, then to [fallback].
     */
    fun filenameFromDisposition(disposition: String?, fallback: String): String {
        if (!disposition.isNullOrBlank()) {
            STAR.find(disposition)?.let { m ->
                val decoded = try {
                    URLDecoder.decode(m.groupValues[2].trim().trim('"'), "UTF-8")
                } catch (_: Exception) {
                    m.groupValues[2].trim().trim('"')
                }
                sanitize(decoded).takeIf { it.isNotBlank() }?.let { return it }
            }
            PLAIN.find(disposition)?.let { m ->
                sanitize(m.groupValues[1].trim().trim('"')).takeIf { it.isNotBlank() }?.let { return it }
            }
        }
        return sanitize(fallback)
    }

    /** Strip any directory parts so a server header can never escape Downloads/. */
    fun sanitize(name: String): String =
        name.substringAfterLast('/').substringAfterLast('\\').replace("\u0000", "").trim().ifEmpty { "mira-photo.jpg" }
}
