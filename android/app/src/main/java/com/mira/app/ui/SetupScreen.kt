package com.mira.app.ui

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.PhoneAndroid
import androidx.compose.material.icons.rounded.PhotoLibrary
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Wifi
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.mira.app.core.Discovery
import com.mira.app.core.Prefs
import com.mira.app.core.SavedServer
import com.mira.app.core.ServerProbe
import com.mira.app.core.ServerUrl
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlin.math.cos
import kotlin.math.sin

/**
 * First screen: finds Mira on the LAN (UDP discovery) or connects to a typed
 * address, then remembers the server. Also reused as the server picker when
 * opened from the app's Settings page.
 */
@Composable
fun SetupScreen(
    currentUrl: String?,
    currentName: String,
    appVersion: String,
    onCancel: (() -> Unit)?,
    onConnected: (url: String, name: String) -> Unit,
) {
    val context = LocalContext.current
    val prefs = remember { Prefs(context) }
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current

    var manual by remember { mutableStateOf("") }
    var scanning by remember { mutableStateOf(true) }
    var discovered by remember { mutableStateOf<List<Discovery.Candidate>>(emptyList()) }
    var scanKey by remember { mutableIntStateOf(0) }
    var busyUrl by remember { mutableStateOf<String?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var history by remember { mutableStateOf(prefs.history()) }

    LaunchedEffect(scanKey) {
        scanning = true
        discovered = withContext(Dispatchers.IO) { Discovery.scan() }
        scanning = false
    }

    if (onCancel != null) {
        BackHandler(onBack = onCancel)
    }

    fun connect(raw: String, label: String?) {
        if (busyUrl != null) return
        val url = ServerUrl.normalize(raw)
        if (url == null) {
            error = "地址格式不对，请输入类似 192.168.1.10:8686 的地址。"
            return
        }
        error = null
        busyUrl = url
        focus.clearFocus()
        scope.launch {
            val res = withContext(Dispatchers.IO) { ServerProbe.check(url) }
            busyUrl = null
            when (res) {
                is ServerProbe.Result.Ok -> onConnected(url, label?.takeIf { it.isNotBlank() } ?: res.info.name)
                is ServerProbe.Result.Fail -> error = res.message
            }
        }
    }

    val form: @Composable () -> Unit = {
        FormCard(
            manual = manual,
            onManualChange = { manual = it },
            scanning = scanning,
            discovered = discovered,
            onRescan = { scanKey += 1 },
            busyUrl = busyUrl,
            error = error,
            history = history,
            currentUrl = currentUrl,
            onConnect = { raw, label -> connect(raw, label) },
            onForget = { url ->
                prefs.forget(url)
                history = prefs.history()
            },
        )
    }

    BoxWithConstraints(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .windowInsetsPadding(WindowInsets.safeDrawing),
    ) {
        val wide = maxWidth >= 760.dp && maxHeight >= 420.dp
        if (wide) {
            Row(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(horizontal = 40.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                BrandPane(
                    appVersion = appVersion,
                    modifier = Modifier
                        .weight(0.9f)
                        .verticalScroll(rememberScrollState())
                        .padding(end = 28.dp),
                )
                Box(
                    modifier = Modifier
                        .weight(1.1f)
                        .verticalScroll(rememberScrollState()),
                ) {
                    form()
                }
            }
        } else {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 18.dp, vertical = 12.dp),
            ) {
                if (onCancel != null) {
                    TextButton(onClick = onCancel, contentPadding = PaddingValues(horizontal = 6.dp, vertical = 4.dp)) {
                        Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(if (currentName.isNotBlank()) "返回 $currentName" else "返回")
                    }
                }
                BrandHeader(appVersion)
                Spacer(Modifier.height(16.dp))
                form()
                Spacer(Modifier.height(18.dp))
            }
        }
    }
}

/* ------------------------------------------------------------------ brand */

@Composable
private fun MiraLogo(size: Dp, modifier: Modifier = Modifier) {
    Canvas(modifier = modifier.size(size)) {
        val w = this.size.width
        val corner = w * (11.5f / 40f)
        drawRoundRect(
            brush = Brush.linearGradient(
                colors = listOf(Color(0xFF41CBC4), Color(0xFF12A0A0), MiraColors.BrandDeep),
                start = Offset.Zero,
                end = Offset(w, w),
            ),
            cornerRadius = CornerRadius(corner, corner),
        )
        val c = Offset(w / 2f, w / 2f)
        drawCircle(
            color = Color.White,
            radius = w * (10.1f / 40f),
            center = c,
            style = Stroke(width = w * (2.1f / 40f)),
        )
        drawCircle(color = Color.White, radius = w * (3.9f / 40f), center = c)
        for (i in 0 until 8) {
            val a = Math.PI / 4.0 * i
            val dx = cos(a).toFloat()
            val dy = sin(a).toFloat()
            drawLine(
                color = Color.White,
                start = Offset(c.x + dx * w * 10.1f / 40f, c.y + dy * w * 10.1f / 40f),
                end = Offset(c.x + dx * w * 6.1f / 40f, c.y + dy * w * 6.1f / 40f),
                strokeWidth = w * (1.75f / 40f),
                cap = StrokeCap.Round,
            )
        }
        drawRoundRect(
            color = Color.White.copy(alpha = 0.22f),
            cornerRadius = CornerRadius(corner, corner),
            style = Stroke(width = w * (0.6f / 40f)),
        )
    }
}

@Composable
private fun BrandPane(appVersion: String, modifier: Modifier = Modifier) {
    Column(modifier = modifier, verticalArrangement = Arrangement.spacedBy(0.dp)) {
        MiraLogo(size = 72.dp)
        Spacer(Modifier.height(18.dp))
        Text(
            text = "Mira",
            style = MaterialTheme.typography.displaySmall,
            fontWeight = FontWeight.Bold,
            letterSpacing = (-0.5).sp,
            color = MaterialTheme.colorScheme.onBackground,
        )
        Text(
            text = "弥光相册",
            style = MaterialTheme.typography.titleMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(18.dp))
        Text(
            text = "安静、好看的家庭照片墙。\n索引与缩略图常驻固态盘，照片留在机械盘，平时不打扰任何一块硬盘。",
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            lineHeight = 22.sp,
        )
        Spacer(Modifier.height(20.dp))
        FeatureLine(Icons.Rounded.PhotoLibrary, "照片墙 · 相册 · 时间 · 地点，全部功能都在")
        FeatureLine(Icons.Rounded.Wifi, "局域网直连，不经过云端，不消耗流量")
        FeatureLine(Icons.Rounded.PhoneAndroid, "手机与平板通用，横屏竖屏都适配")
        Spacer(Modifier.height(18.dp))
        Text(
            text = "Android App $appVersion",
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.8f),
        )
    }
}

@Composable
private fun BrandHeader(appVersion: String) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        MiraLogo(size = 44.dp)
        Spacer(Modifier.width(12.dp))
        Column {
            Row(verticalAlignment = Alignment.Bottom) {
                Text(
                    text = "Mira",
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = (-0.3).sp,
                    color = MaterialTheme.colorScheme.onBackground,
                )
                Spacer(Modifier.width(8.dp))
                Text(
                    text = "弥光相册",
                    style = MaterialTheme.typography.labelLarge,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(bottom = 2.dp),
                )
            }
            Text(
                text = "Android App $appVersion · 局域网连接",
                style = MaterialTheme.typography.labelMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.8f),
            )
        }
    }
}

@Composable
private fun FeatureLine(icon: androidx.compose.ui.graphics.vector.ImageVector, text: String) {
    Row(
        modifier = Modifier.padding(vertical = 5.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            modifier = Modifier
                .size(30.dp)
                .clip(CircleShape)
                .background(MaterialTheme.colorScheme.primaryContainer),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, contentDescription = null, tint = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.size(16.dp))
        }
        Spacer(Modifier.width(10.dp))
        Text(
            text = text,
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onBackground,
        )
    }
}

/* ------------------------------------------------------------------- form */

@Composable
private fun FormCard(
    manual: String,
    onManualChange: (String) -> Unit,
    scanning: Boolean,
    discovered: List<Discovery.Candidate>,
    onRescan: () -> Unit,
    busyUrl: String?,
    error: String?,
    history: List<SavedServer>,
    currentUrl: String?,
    onConnect: (raw: String, label: String?) -> Unit,
    onForget: (String) -> Unit,
) {
    val focus = LocalFocusManager.current
    val busy = busyUrl != null

    Card(
        shape = RoundedCornerShape(26.dp),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
        elevation = CardDefaults.cardElevation(defaultElevation = 0.dp),
        modifier = Modifier.widthIn(max = 560.dp).fillMaxWidth(),
    ) {
        Column(
            modifier = Modifier.padding(horizontal = 20.dp, vertical = 20.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(
                    text = "连接你的 Mira",
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    text = "手机和运行 Mira 的设备要连在同一个 Wi-Fi / 局域网里。",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }

            // ---- nearby servers
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = "附近的服务器",
                    style = MaterialTheme.typography.labelLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface,
                    modifier = Modifier.weight(1f),
                )
                TextButton(onClick = onRescan, enabled = !scanning && !busy) {
                    if (scanning) {
                        CircularProgressIndicator(
                            modifier = Modifier.size(14.dp),
                            strokeWidth = 2.dp,
                            color = MaterialTheme.colorScheme.primary,
                        )
                        Spacer(Modifier.width(6.dp))
                        Text("搜索中…")
                    } else {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text("重新搜索")
                    }
                }
            }

            if (discovered.isEmpty()) {
                Surface(
                    shape = RoundedCornerShape(14.dp),
                    color = MaterialTheme.colorScheme.surfaceVariant,
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Row(
                        modifier = Modifier.padding(horizontal = 14.dp, vertical = 12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Icon(
                            Icons.Rounded.Wifi,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.size(18.dp),
                        )
                        Spacer(Modifier.width(10.dp))
                        Text(
                            text = if (scanning) {
                                "正在搜索局域网里的 Mira…"
                            } else {
                                "没有自动找到服务器。确认 Mira 已启动（并在 docker-compose 里映射了 47899/udp），或在下面手动输入地址。"
                            },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            lineHeight = 19.sp,
                        )
                    }
                }
            } else {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    discovered.forEach { c ->
                        ServerRow(
                            candidate = c,
                            busy = busyUrl == c.url,
                            enabled = !busy,
                            onClick = { onConnect(c.url, c.name) },
                        )
                    }
                }
            }

            // ---- manual entry
            Row(verticalAlignment = Alignment.CenterVertically) {
                HorizontalDivider(Modifier.weight(1f), color = MaterialTheme.colorScheme.outlineVariant)
                Text(
                    text = "或手动输入地址",
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 10.dp),
                )
                HorizontalDivider(Modifier.weight(1f), color = MaterialTheme.colorScheme.outlineVariant)
            }

            OutlinedTextField(
                value = manual,
                onValueChange = onManualChange,
                modifier = Modifier.fillMaxWidth(),
                singleLine = true,
                enabled = !busy,
                shape = RoundedCornerShape(14.dp),
                label = { Text("服务器地址") },
                placeholder = { Text("192.168.1.10:8686") },
                leadingIcon = { Icon(Icons.Rounded.Dns, contentDescription = null) },
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Go),
                keyboardActions = KeyboardActions(onGo = { onConnect(manual, null) }),
                isError = error != null,
            )

            if (error != null) {
                Row(verticalAlignment = Alignment.Top) {
                    Icon(
                        Icons.Rounded.ErrorOutline,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.error,
                        modifier = Modifier.size(17.dp).padding(top = 1.dp),
                    )
                    Spacer(Modifier.width(6.dp))
                    Text(
                        text = error,
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.error,
                        lineHeight = 19.sp,
                    )
                }
            }

            Button(
                onClick = { onConnect(manual, null) },
                enabled = !busy && manual.isNotBlank(),
                modifier = Modifier.fillMaxWidth().height(48.dp),
                shape = RoundedCornerShape(14.dp),
            ) {
                if (busy) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(17.dp),
                        strokeWidth = 2.dp,
                        color = MaterialTheme.colorScheme.onPrimary,
                    )
                    Spacer(Modifier.width(8.dp))
                    Text("正在连接…")
                } else {
                    Text("连接", fontWeight = FontWeight.SemiBold)
                }
            }

            if (history.isNotEmpty()) {
                Text(
                    text = "最近连接",
                    style = MaterialTheme.typography.labelLarge,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface,
                    modifier = Modifier.padding(top = 2.dp),
                )
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    history.forEach { s ->
                        HistoryRow(
                            server = s,
                            current = s.url == currentUrl,
                            busy = busyUrl == s.url,
                            enabled = !busy,
                            onClick = { onConnect(s.url, s.name) },
                            onForget = { onForget(s.url) },
                        )
                    }
                }
            }

            Row(
                modifier = Modifier.padding(top = 2.dp),
                verticalAlignment = Alignment.Top,
            ) {
                Icon(
                    Icons.Rounded.Lock,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.75f),
                    modifier = Modifier.size(13.dp).padding(top = 2.dp),
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    text = "只在这台设备上保存服务器地址；整理、上传与删除都发生在 Mira 服务器上。地址以后可在「设置 → Android App」里更换。",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.9f),
                    lineHeight = 16.sp,
                )
            }
        }
    }
}

@Composable
private fun ServerRow(
    candidate: Discovery.Candidate,
    busy: Boolean,
    enabled: Boolean,
    onClick: () -> Unit,
) {
    val shape = RoundedCornerShape(16.dp)
    Surface(
        shape = shape,
        color = MaterialTheme.colorScheme.surfaceVariant,
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .clickable(enabled = enabled, onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 11.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                modifier = Modifier
                    .size(38.dp)
                    .clip(RoundedCornerShape(12.dp))
                    .background(MaterialTheme.colorScheme.primaryContainer),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    Icons.Rounded.Dns,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onPrimaryContainer,
                    modifier = Modifier.size(19.dp),
                )
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(
                    text = candidate.name,
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    text = buildString {
                        append(ServerUrl.display(candidate.url))
                        if (candidate.version.isNotBlank()) append(" · v${candidate.version}")
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.width(8.dp))
            if (busy) {
                CircularProgressIndicator(
                    modifier = Modifier.size(18.dp),
                    strokeWidth = 2.dp,
                    color = MaterialTheme.colorScheme.primary,
                )
            } else {
                Icon(
                    Icons.Rounded.ChevronRight,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun HistoryRow(
    server: SavedServer,
    current: Boolean,
    busy: Boolean,
    enabled: Boolean,
    onClick: () -> Unit,
    onForget: () -> Unit,
) {
    val shape = RoundedCornerShape(14.dp)
    Surface(
        shape = shape,
        color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.6f),
        modifier = Modifier
            .fillMaxWidth()
            .clip(shape)
            .clickable(enabled = enabled, onClick = onClick),
    ) {
        Row(
            modifier = Modifier.padding(start = 14.dp, end = 4.dp, top = 4.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f).padding(vertical = 6.dp)) {
                Text(
                    text = if (server.name.isNotBlank()) server.name else ServerUrl.display(server.url),
                    style = MaterialTheme.typography.bodyMedium,
                    fontWeight = FontWeight.Medium,
                    color = MaterialTheme.colorScheme.onSurface,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    text = if (current) "${ServerUrl.display(server.url)} · 当前" else ServerUrl.display(server.url),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            if (busy) {
                CircularProgressIndicator(
                    modifier = Modifier.size(16.dp).padding(end = 10.dp),
                    strokeWidth = 2.dp,
                    color = MaterialTheme.colorScheme.primary,
                )
            } else {
                IconButton(onClick = onForget, enabled = enabled) {
                    Icon(
                        Icons.Rounded.Close,
                        contentDescription = "从最近连接里移除",
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.size(17.dp),
                    )
                }
            }
        }
    }
}
