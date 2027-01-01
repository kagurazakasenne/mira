package com.mira.app.ui

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color

/** Palette shared with the web UI (web/src/styles.css). */
object MiraColors {
    val LightBg = Color(0xFFF5F5F7)
    val DarkBg = Color(0xFF0D0F12)
    val Brand = Color(0xFF0B8789)
    val BrandBright = Color(0xFF23B8B2)
    val BrandDeep = Color(0xFF075F6D)
}

private val LightScheme = lightColorScheme(
    primary = Color(0xFF0B8789),
    onPrimary = Color.White,
    primaryContainer = Color(0xFFD3F0EF),
    onPrimaryContainer = Color(0xFF04393C),
    secondary = Color(0xFF0B8789),
    onSecondary = Color.White,
    secondaryContainer = Color(0xFFD3F0EF),
    onSecondaryContainer = Color(0xFF04393C),
    background = MiraColors.LightBg,
    onBackground = Color(0xFF16181C),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF16181C),
    surfaceVariant = Color(0xFFECEEF2),
    onSurfaceVariant = Color(0xFF5A6270),
    outline = Color(0xFFB9C0CA),
    outlineVariant = Color(0xFFE1E4EA),
    error = Color(0xFFC9342F),
    onError = Color.White,
    errorContainer = Color(0xFFFBE4E2),
    onErrorContainer = Color(0xFF7A1A16),
)

private val DarkScheme = darkColorScheme(
    primary = MiraColors.BrandBright,
    onPrimary = Color(0xFF03201F),
    primaryContainer = Color(0xFF0E3A3C),
    onPrimaryContainer = Color(0xFFB9EFEC),
    secondary = MiraColors.BrandBright,
    onSecondary = Color(0xFF03201F),
    secondaryContainer = Color(0xFF0E3A3C),
    onSecondaryContainer = Color(0xFFB9EFEC),
    background = MiraColors.DarkBg,
    onBackground = Color(0xFFF1F3F6),
    surface = Color(0xFF15181D),
    onSurface = Color(0xFFF1F3F6),
    surfaceVariant = Color(0xFF1C2027),
    onSurfaceVariant = Color(0xFF9AA3B2),
    outline = Color(0xFF3A414C),
    outlineVariant = Color(0xFF232830),
    error = Color(0xFFFF6B63),
    onError = Color(0xFF2A0605),
    errorContainer = Color(0xFF3B1512),
    onErrorContainer = Color(0xFFFFD5D1),
)

@Composable
fun MiraTheme(dark: Boolean, content: @Composable () -> Unit) {
    MaterialTheme(colorScheme = if (dark) DarkScheme else LightScheme, content = content)
}
