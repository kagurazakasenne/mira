package com.mira.app.ui

import android.annotation.SuppressLint
import android.app.Activity
import android.app.DownloadManager
import android.content.Context
import android.content.ContextWrapper
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.Color as AndroidColor
import android.net.Uri
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.view.View
import android.view.ViewGroup
import android.webkit.CookieManager
import android.webkit.JavascriptInterface
import android.webkit.URLUtil
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CloudOff
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.Button
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.mira.app.core.Downloads
import com.mira.app.core.ServerUrl

/** JS bridge exposed to the web UI as `window.MiraApp` (see web/src/lib/native.ts). */
class MiraBridge(
    private val version: String,
    private val serverUrl: String,
    private val onTheme: (String) -> Unit,
    private val onOpenPicker: () -> Unit,
) {
    @JavascriptInterface
    fun setTheme(theme: String) {
        if (theme == "light" || theme == "dark") onTheme(theme)
    }

    @JavascriptInterface
    fun openServerPicker() {
        onOpenPicker()
    }

    @JavascriptInterface
    fun getVersion(): String = version

    @JavascriptInterface
    fun getServerUrl(): String = serverUrl
}

/**
 * Hosts the Mira web UI in a WebView: uploads via the system document picker,
 * original-file downloads via DownloadManager, back = in-page history, and the
 * page stays inside the safe area (status bar, cutout, keyboard).
 */
@Composable
fun WebScreen(
    serverUrl: String,
    serverName: String,
    appVersion: String,
    dark: Boolean,
    onTheme: (String) -> Unit,
    onOpenPicker: () -> Unit,
    onExit: () -> Unit,
) {
    // Rebuild the WebView (fresh client + bridge) whenever the server changes.
    key(serverUrl) {
        WebScreenForServer(serverUrl, serverName, appVersion, dark, onTheme, onOpenPicker, onExit)
    }
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun WebScreenForServer(
    serverUrl: String,
    serverName: String,
    appVersion: String,
    dark: Boolean,
    onTheme: (String) -> Unit,
    onOpenPicker: () -> Unit,
    onExit: () -> Unit,
) {
    val context = LocalContext.current
    val mainHandler = remember { Handler(Looper.getMainLooper()) }
    var webView by remember { mutableStateOf<WebView?>(null) }
    var loading by remember { mutableStateOf(true) }
    var error by remember { mutableStateOf<String?>(null) }
    var lastBackAt by remember { mutableLongStateOf(0L) }
    // Real fullscreen for the wall's frame mode (requestFullscreen -> custom view).
    var fullscreenView by remember { mutableStateOf<View?>(null) }
    var fullscreenCallback by remember { mutableStateOf<WebChromeClient.CustomViewCallback?>(null) }

    // <input type=file> from the upload modal -> system picker.
    var pendingFileCallback by remember { mutableStateOf<ValueCallback<Array<Uri>>?>(null) }
    val fileLauncher = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val cb = pendingFileCallback
        pendingFileCallback = null
        if (cb == null) return@rememberLauncherForActivityResult
        val data = result.data
        val uris: Array<Uri>? = when {
            result.resultCode != android.app.Activity.RESULT_OK || data == null -> null
            data.clipData != null -> Array(data.clipData!!.itemCount) { data.clipData!!.getItemAt(it).uri }
            data.data != null -> arrayOf(data.data!!)
            else -> null
        }
        cb.onReceiveValue(uris)
    }

    val bridge = remember(serverUrl) {
        MiraBridge(
            version = appVersion,
            serverUrl = serverUrl,
            onTheme = { theme -> mainHandler.post { onTheme(theme) } },
            onOpenPicker = { mainHandler.post { onOpenPicker() } },
        )
    }

    fun leaveFullscreen() {
        val v = fullscreenView
        if (v != null) {
            (v.parent as? ViewGroup)?.removeView(v)
            fullscreenView = null
            fullscreenCallback?.onCustomViewHidden()
            fullscreenCallback = null
        }
        context.findActivity()?.let { activity ->
            WindowCompat.getInsetsController(activity.window, activity.window.decorView)
                .show(WindowInsetsCompat.Type.systemBars())
        }
    }

    BackHandler(enabled = true) {
        val wv = webView
        if (fullscreenView != null) {
            leaveFullscreen()
        } else if (error != null) {
            error = null
            wv?.reload()
        } else if (wv != null && wv.canGoBack()) {
            wv.goBack()
        } else {
            val now = System.currentTimeMillis()
            if (now - lastBackAt < 2000) {
                onExit()
            } else {
                lastBackAt = now
                Toast.makeText(context, "再按一次退出 Mira", Toast.LENGTH_SHORT).show()
            }
        }
    }

    DisposableEffect(Unit) {
        onDispose {
            pendingFileCallback?.onReceiveValue(null)
            pendingFileCallback = null
            fullscreenView?.let { v -> (v.parent as? ViewGroup)?.removeView(v) }
            fullscreenView = null
            fullscreenCallback = null
            webView?.let { wv ->
                wv.stopLoading()
                wv.removeJavascriptInterface("MiraApp")
                (wv.parent as? ViewGroup)?.removeView(wv)
                wv.destroy()
            }
            webView = null
        }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(if (dark) MiraColors.DarkBg else MiraColors.LightBg)
            .windowInsetsPadding(WindowInsets.safeDrawing),
    ) {
        AndroidView(
            modifier = Modifier.fillMaxSize(),
            factory = { ctx ->
                WebView(ctx).apply {
                    layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
                    setBackgroundColor(AndroidColor.parseColor(if (dark) "#0d0f12" else "#f5f5f7"))
                    overScrollMode = android.view.View.OVER_SCROLL_NEVER
                    settings.apply {
                        javaScriptEnabled = true
                        domStorageEnabled = true
                        loadWithOverviewMode = true
                        useWideViewPort = true
                        setSupportZoom(false)
                        builtInZoomControls = false
                        displayZoomControls = false
                        mediaPlaybackRequiresUserGesture = false
                        mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
                        allowFileAccess = false
                        allowContentAccess = false
                        textZoom = 100
                        cacheMode = WebSettings.LOAD_DEFAULT
                        userAgentString = "$userAgentString MiraApp/$appVersion"
                    }
                    CookieManager.getInstance().setAcceptCookie(true)
                    addJavascriptInterface(bridge, "MiraApp")

                    webViewClient = object : WebViewClient() {
                        override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                            val url = request.url.toString()
                            if (ServerUrl.sameOrigin(url, serverUrl)) return false
                            return openExternally(ctx, url)
                        }

                        override fun onPageStarted(view: WebView, url: String?, favicon: Bitmap?) {
                            loading = true
                        }

                        override fun onPageFinished(view: WebView, url: String?) {
                            loading = false
                            // Make sure the address really serves Mira and not some other box.
                            view.evaluateJavascript(
                                "(function(){try{return (document.querySelector('#root') && document.querySelector('meta[name=\"theme-color\"]')) ? 'mira' : 'other';}catch(e){return 'other';}})()",
                            ) { value ->
                                if (value != null && value.contains("other")) {
                                    error = "这个地址能打开，但不是 Mira 服务器。请检查端口，或换一个地址。"
                                }
                            }
                        }

                        override fun onReceivedError(view: WebView, request: WebResourceRequest, err: WebResourceError) {
                            if (request.isForMainFrame) {
                                loading = false
                                error = "连接不上 Mira（${err.description}）。请确认服务器正在运行，并且手机和它在同一个局域网。"
                            }
                        }

                        override fun onReceivedHttpError(view: WebView, request: WebResourceRequest, err: android.webkit.WebResourceResponse) {
                            if (request.isForMainFrame && err.statusCode >= 400) {
                                loading = false
                                error = "服务器返回 HTTP ${err.statusCode}：这个端口可能不是 Mira，请检查地址。"
                            }
                        }
                    }

                    webChromeClient = object : WebChromeClient() {
                        override fun onShowFileChooser(
                            webView: WebView,
                            filePathCallback: ValueCallback<Array<Uri>>,
                            fileChooserParams: FileChooserParams,
                        ): Boolean {
                            pendingFileCallback?.onReceiveValue(null)
                            pendingFileCallback = filePathCallback
                            return try {
                                fileLauncher.launch(pickImagesIntent(fileChooserParams))
                                true
                            } catch (_: Exception) {
                                pendingFileCallback = null
                                filePathCallback.onReceiveValue(null)
                                false
                            }
                        }

                        // 相框模式 calls requestFullscreen(): host the page full screen
                        // and hide the system bars until fullscreen ends.
                        override fun onShowCustomView(view: View, callback: CustomViewCallback) {
                            if (fullscreenView != null) {
                                callback.onCustomViewHidden()
                                return
                            }
                            val activity = ctx.findActivity()
                            if (activity == null) {
                                callback.onCustomViewHidden()
                                return
                            }
                            val root = activity.findViewById<ViewGroup>(android.R.id.content)
                            root.addView(
                                view,
                                ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT),
                            )
                            fullscreenView = view
                            fullscreenCallback = callback
                            WindowCompat.getInsetsController(activity.window, activity.window.decorView).apply {
                                systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
                                hide(WindowInsetsCompat.Type.systemBars())
                            }
                        }

                        override fun onHideCustomView() {
                            val v = fullscreenView ?: return
                            (v.parent as? ViewGroup)?.removeView(v)
                            fullscreenView = null
                            fullscreenCallback?.onCustomViewHidden()
                            fullscreenCallback = null
                            ctx.findActivity()?.let { activity ->
                                WindowCompat.getInsetsController(activity.window, activity.window.decorView)
                                    .show(WindowInsetsCompat.Type.systemBars())
                            }
                        }
                    }

                    setDownloadListener { url, _, contentDisposition, mimetype, _ ->
                        try {
                            val fallback = URLUtil.guessFileName(url, null, mimetype)
                            val name = Downloads.filenameFromDisposition(contentDisposition, fallback)
                            val request = DownloadManager.Request(Uri.parse(url))
                                .setMimeType(mimetype)
                                .setTitle(name)
                                .setDescription("Mira · 原图")
                                .setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED)
                                .setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, name)
                            val dm = ctx.getSystemService(Context.DOWNLOAD_SERVICE) as DownloadManager
                            dm.enqueue(request)
                            Toast.makeText(ctx, "已开始下载原图，可在系统「下载」里查看", Toast.LENGTH_SHORT).show()
                        } catch (_: Exception) {
                            Toast.makeText(ctx, "下载失败，请稍后再试", Toast.LENGTH_SHORT).show()
                        }
                    }

                    webView = this
                    loadUrl("$serverUrl/")
                }
            },
            update = { wv ->
                wv.setBackgroundColor(AndroidColor.parseColor(if (dark) "#0d0f12" else "#f5f5f7"))
            },
        )

        if (loading && error == null) {
            LinearProgressIndicator(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(2.dp)
                    .align(Alignment.TopCenter),
                color = MaterialTheme.colorScheme.primary,
                trackColor = Color.Transparent,
            )
        }

        val message = error
        if (message != null) {
            Surface(
                modifier = Modifier.fillMaxSize(),
                color = MaterialTheme.colorScheme.background,
            ) {
                ErrorPane(
                    message = message,
                    serverUrl = serverUrl,
                    serverName = serverName,
                    onRetry = {
                        error = null
                        loading = true
                        webView?.reload()
                    },
                    onChangeServer = onOpenPicker,
                )
            }
        }
    }
}

@Composable
private fun ErrorPane(
    message: String,
    serverUrl: String,
    serverName: String,
    onRetry: () -> Unit,
    onChangeServer: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 28.dp),
        verticalArrangement = androidx.compose.foundation.layout.Arrangement.Center,
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(
            modifier = Modifier
                .size(72.dp)
                .clip(CircleShape)
                .background(MaterialTheme.colorScheme.primaryContainer),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                Icons.Rounded.CloudOff,
                contentDescription = null,
                tint = MaterialTheme.colorScheme.onPrimaryContainer,
                modifier = Modifier.size(34.dp),
            )
        }
        Spacer(Modifier.height(18.dp))
        Text(
            text = "连接不上 Mira",
            style = MaterialTheme.typography.titleLarge,
            fontWeight = FontWeight.Bold,
            color = MaterialTheme.colorScheme.onBackground,
        )
        Spacer(Modifier.height(8.dp))
        Text(
            text = message,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
            lineHeight = 22.sp,
            modifier = Modifier.widthIn(max = 420.dp),
        )
        Spacer(Modifier.height(10.dp))
        Text(
            text = (if (serverName.isNotBlank()) "$serverName · " else "") + ServerUrl.display(serverUrl),
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.primary,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(22.dp))
        Button(
            onClick = onRetry,
            shape = RoundedCornerShape(14.dp),
            modifier = Modifier.widthIn(max = 300.dp).fillMaxWidth().height(48.dp),
        ) {
            Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(17.dp))
            Spacer(Modifier.width(7.dp))
            Text("重新连接", fontWeight = FontWeight.SemiBold)
        }
        Spacer(Modifier.height(10.dp))
        OutlinedButton(
            onClick = onChangeServer,
            shape = RoundedCornerShape(14.dp),
            modifier = Modifier.widthIn(max = 300.dp).fillMaxWidth().height(46.dp),
        ) {
            Text("更换服务器")
        }
        Spacer(Modifier.height(18.dp))
        Text(
            text = "请确认手机和服务器连的是同一个 Wi-Fi，Mira 正在运行，并且地址与端口正确。",
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            textAlign = TextAlign.Center,
            lineHeight = 18.sp,
            modifier = Modifier.widthIn(max = 380.dp),
        )
    }
}

/** Mira only uploads images: open the system picker filtered to images, multi-select. */
private fun pickImagesIntent(params: WebChromeClient.FileChooserParams): Intent {
    val accept = params.acceptTypes?.map { it.trim().lowercase() }?.filter { it.isNotEmpty() } ?: emptyList()
    val imagesOnly = accept.isEmpty() || accept.all { it.startsWith("image/") || it.startsWith(".") }
    val intent = Intent(Intent.ACTION_GET_CONTENT).apply {
        addCategory(Intent.CATEGORY_OPENABLE)
        type = if (imagesOnly) "image/*" else "*/*"
        putExtra(Intent.EXTRA_ALLOW_MULTIPLE, params.mode == WebChromeClient.FileChooserParams.MODE_OPEN_MULTIPLE)
        if (!imagesOnly) {
            val mimes = accept.filter { it.contains('/') }
            if (mimes.isNotEmpty()) putExtra(Intent.EXTRA_MIME_TYPES, mimes.toTypedArray())
        }
    }
    return Intent.createChooser(intent, "选择照片")
}

private fun Context.findActivity(): Activity? {
    var ctx: Context = this
    while (ctx is ContextWrapper) {
        if (ctx is Activity) return ctx
        ctx = ctx.baseContext
    }
    return null
}

/** Opens links that leave the Mira origin in the system browser. */
private fun openExternally(context: Context, url: String): Boolean {
    return try {
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
        true
    } catch (_: Exception) {
        false
    }
}
