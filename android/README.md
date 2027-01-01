# Mira · Android App

Mira 的原生 Android 外壳：一个轻量的 Kotlin + Jetpack Compose 应用，负责**在局域网里找到 Mira 服务器**，然后用 WebView 承载完整的 Mira 网页界面。所有照片整理、上传、重命名、删除都仍然发生在服务器上，App 不保存任何照片。

- 系统要求：Android 10（API 29）及以上；`targetSdk 35`
- 权限：仅 `INTERNET`、`ACCESS_NETWORK_STATE`（不需要存储、定位、相机权限）
- 安装包：[`../docs/Mira-1.1.0-android.apk`](../docs/Mira-1.1.0-android.apk)（约 2 MB，已签名）

## 它做了什么

| 场景 | 实现 |
| --- | --- |
| 首次启动 | `SetupScreen`：自动搜索局域网（`Discovery.scan()`），列出服务器名字 / 地址 / 版本；也可手动输入 `IP:端口`，或从「最近连接」里选 |
| 校验地址 | `ServerProbe.check()` 请求 `GET /api/health`，必须返回 `ok:true` 且带 `version`，顺便取服务器名字 |
| 记住服务器 | `Prefs`（SharedPreferences）：当前服务器、最近 4 个服务器、上次主题 |
| 局域网发现 | 向 UDP `47899` 发送 `MIRA-DISCOVER-1`：广播地址 + 每个私有网卡的 /24 单播探测（Docker 端口映射不转发广播）；服务端由 `internal/discovery` 应答 JSON |
| 网页承载 | `WebScreen`：WebView 加载 `http://<服务器>/`，`WebViewClient` 只让同源地址留在 WebView，外链交给系统浏览器 |
| 上传 | `onShowFileChooser` → 系统照片选择器（`ACTION_GET_CONTENT`，`image/*`，多选） |
| 下载原图 | `DownloadListener` → 系统 `DownloadManager`，文件名按 `Content-Disposition` 的 RFC 5987 `filename*` 解码（`Downloads.filenameFromDisposition`） |
| 相框模式 | `onShowCustomView / onHideCustomView`：真全屏并隐藏系统栏，返回键优先退出全屏 |
| 返回键 | 先页内后退，再首页「2 秒内再按一次退出」 |
| 主题同步 | 网页调用 `window.MiraApp.setTheme('light'|'dark')`，壳同步状态栏 / 导航栏图标颜色与 WebView 背景色 |
| 设置页卡片 | 网页检测到 `window.MiraApp` 后在「设置」里显示 Android App 卡片：服务器地址、App 版本、「更换服务器」（调用 `MiraApp.openServerPicker()`） |
| 服务端口变更 | 网页「设置 → 服务端口」保存后，服务器的下一次发现应答立即报告新端口（无需重启）；直接运行时网页会调用 `MiraApp.openServerPicker()` 回到连接页，重新搜索即可连接新端口 |
| 连接失败 | 原生错误页：原因（超时 / 连不上 / 不是 Mira / HTTP 状态码）+「重新连接」+「更换服务器」 |
| 横竖屏 / 平板 | 不锁定方向，`configChanges` 保留 WebView 与页面状态；`resizeableActivity` 支持分屏；平板沿用网页的侧边栏布局，手机使用底部标签栏（横屏为紧凑栏 + 宽幅拼图） |
| 系统栏 / 键盘 | `WindowInsets.safeDrawing` 统一让出状态栏、刘海与输入法；`enableEdgeToEdge()` |

## 源码结构

```
android/
├── app/build.gradle.kts                 ← minSdk 29 / targetSdk 35、Compose、R8、签名
├── app/proguard-rules.pro               ← 保留 @JavascriptInterface 桥接方法
├── keystore/keystore.properties.example ← 签名配置示例（真实密钥不入库）
└── app/src
    ├── main/AndroidManifest.xml         ← 权限、明文 HTTP（局域网）、configChanges、resizeableActivity
    ├── main/java/com/mira/app
    │   ├── MainActivity.kt              ← 连接页 / WebView 页切换、状态栏明暗
    │   ├── core/ServerUrl.kt            ← 地址规范化（补 http:// 与默认端口 8686、校验 scheme）
    │   ├── core/Discovery.kt            ← UDP 发现：广播 + 私有网段 /24 探测 + 应答解析
    │   ├── core/ServerProbe.kt          ← /api/health 校验与中文错误提示
    │   ├── core/Downloads.kt            ← Content-Disposition 文件名解析与路径清洗
    │   ├── core/Prefs.kt                ← 服务器、最近连接、主题
    │   └── ui/{SetupScreen,WebScreen,MiraTheme}.kt
    ├── main/res                         ← 自适应图标（Mira 光圈标）、浅色 / 深色主题、网络安全配置
    └── test/java/com/mira/app           ← 14 个 JVM 单元测试（ServerUrl / Discovery / Downloads）
```

## 构建

需要 JDK 17+、Android SDK Platform 35 与 Build-Tools 35。

```bash
cd android
./gradlew :app:testReleaseUnitTest    # 14 个单元测试
./gradlew :app:assembleRelease        # app/build/outputs/apk/release/app-release.apk
```

- `local.properties` 写 `sdk.dir=<Android SDK 路径>`，或设置 `ANDROID_HOME`。
- 依赖版本：Gradle 8.13、AGP 8.9.1、Kotlin 2.1.20、Compose BOM 2025.04.01、activity-compose 1.10.1。
- 发布版开启 R8（`isMinifyEnabled` / `isShrinkResources`），安装包约 2 MB。
- 签名：仓库不含发布密钥。自行发布时把 `keystore/keystore.properties.example` 复制为 `keystore/keystore.properties`，填入自己的 keystore 路径、密码与别名；没有该文件时 `assembleRelease` 仍可构建，但 APK 未签名。

## 服务器端要求

```yaml
ports:
  - "8686:8080"
  - "47899:47899/udp"
environment:
  MIRA_DISCOVERY_HTTP_PORT: "8686"   # 发现应答里告诉 App 的 HTTP 端口，与端口映射一致（网页「服务端口」保存后以保存值为准）
  # MIRA_SERVER_NAME: "客厅主机"      # 可选，App 发现列表与设置页显示的名字
```

- 不映射 `47899/udp` 也能用：手动输入地址即可；`MIRA_DISCOVERY=0` 可完全关闭发现应答。
- 服务器只回 `{"service":"mira","name","version","http_port"}`，不暴露照片库信息，也不读取机械盘。
- 改端口有两种做法：在网页「设置 → 服务端口」里改（App 自动发现立即报告新端口），或直接改 compose 的 `ports` 映射并同步 `MIRA_DISCOVERY_HTTP_PORT`。

## 已验证 / 未验证

- 已验证：Gradle 发布构建成功、R8 后 `MiraBridge` 的 `@JavascriptInterface` 方法保留、APK v2 签名有效、`aapt2` 清单（minSdk 29 / targetSdk 35 / 明文 HTTP / `resizeableActivity` / 仅两个权限）正确、14 个单元测试通过；用与 App 相同的探测逻辑（广播 + /24 单播）在真实局域网里找到了 Docker 中的 Mira 容器并取得正确 JSON；网页端在平板竖屏 / 横屏、手机竖屏 / 横屏四种视口下通过 71 项 UI 断言（含注入 `window.MiraApp` 的桥接检查与服务端口的保存、发现端口实时变化与端口不一致提示）。
- 未验证：本环境没有 Android 真机或模拟器，App 的实际安装、首次发现、上传 / 下载、全屏相框与旋转尚未在设备上跑过；首次真机使用如遇问题请先看「连接你的 Mira」页给出的错误原因。
