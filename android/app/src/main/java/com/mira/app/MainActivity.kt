package com.mira.app

import android.graphics.Color as AndroidColor
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.background
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import com.mira.app.core.Prefs
import com.mira.app.ui.MiraColors
import com.mira.app.ui.MiraTheme
import com.mira.app.ui.SetupScreen
import com.mira.app.ui.WebScreen

class MainActivity : ComponentActivity() {
    private lateinit var prefs: Prefs

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        prefs = Prefs(this)
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.auto(AndroidColor.TRANSPARENT, AndroidColor.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.auto(AndroidColor.TRANSPARENT, AndroidColor.TRANSPARENT),
        )
        setContent {
            val systemDark = isSystemInDarkTheme()
            var server by remember { mutableStateOf(prefs.serverUrl) }
            var serverName by remember { mutableStateOf(prefs.serverName ?: "") }
            var picking by remember { mutableStateOf(false) }
            var webDark by remember {
                mutableStateOf(prefs.lastTheme?.let { it == "dark" } ?: systemDark)
            }

            val showSetup = server == null || picking
            val dark = if (showSetup) systemDark else webDark

            val view = LocalView.current
            SideEffect {
                WindowCompat.getInsetsController(window, view).apply {
                    isAppearanceLightStatusBars = !dark
                    isAppearanceLightNavigationBars = !dark
                }
            }

            MiraTheme(dark = dark) {
                Box(
                    modifier = Modifier
                        .fillMaxSize()
                        .background(if (dark) MiraColors.DarkBg else MiraColors.LightBg),
                ) {
                    val current = server
                    if (showSetup || current == null) {
                        SetupScreen(
                            currentUrl = if (picking) current else null,
                            currentName = if (picking) serverName else "",
                            appVersion = BuildConfig.VERSION_NAME,
                            onCancel = if (picking) ({ picking = false }) else null,
                            onConnected = { url, name ->
                                prefs.serverUrl = url
                                prefs.serverName = name
                                prefs.remember(url, name)
                                server = url
                                serverName = name
                                picking = false
                            },
                        )
                    } else {
                        WebScreen(
                            serverUrl = current,
                            serverName = serverName,
                            appVersion = BuildConfig.VERSION_NAME,
                            dark = webDark,
                            onTheme = { theme ->
                                webDark = theme == "dark"
                                prefs.lastTheme = theme
                            },
                            onOpenPicker = { picking = true },
                            onExit = { finish() },
                        )
                    }
                }
            }
        }
    }
}
