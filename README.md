<div align="center">

# Mira · 弥光相册

**把照片留在机械盘，把安静留给 NAS。**

一个为「固态盘跑服务、机械盘放照片」设计的自托管相册：一个 Docker 容器、一套网页界面、一个约 2 MB 的 Android App。

[![License](https://img.shields.io/badge/license-MIT-0b8789)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-0b8789)](go.mod)
[![Android](https://img.shields.io/badge/Android-10%2B-0b8789)](android/README.md)
[![Docker](https://img.shields.io/badge/Docker-compose-0b8789)](docker-compose.yml)

[特色](#特色) · [截图](#截图) · [快速开始](#快速开始) · [Android App](#android-app) · [文档](#文档)

</div>

![照片墙](docs/screenshots/01-wall.png)

## 特色

### 🖥️ 机械盘是真的在休息
很多相册服务一启动就开始扫盘、建缩略图、监听文件变化。Mira 反过来：**只有三件事会读机械盘**——你点「整理照片库」、上传照片、在预览里点「原图 / 下载原图」。

- 浏览、按时间 / 地点筛选、照片墙自动轮换，读的都是固态盘上的索引与缩略图缓存。
- 没有启动扫描、没有文件监听、没有后台定时任务。
- 照片墙没人看的时候，服务端连定时器都不开；有人打开页面才开始轮换。
- 2 核 / 384 MB 的容器里，空闲时只占 3–5 MB 内存；63 张照片首次整理约 4 秒。

### 📁 一个文件夹，就是一个相册
- 不用导入、不建数据库、不改原图——NAS 里照片怎么放，Mira 就怎么显示。
- 照片库根目录下每个一级文件夹是一个相册，散在根目录的照片自动归入「散片」。
- 想新建相册？在网页里输个名字，Mira 帮你 `mkdir` 一个文件夹，拖照片进去就行。

### 🖼️ 照片墙
- 8 格不对称拼图，随机但「相册均衡」，不会一屏全是同一个相册。
- 默认每 2 分钟换一批，可在设置里调成 2–60 分钟；随时暂停或手动换一批。
- 相框模式全屏无干扰，适合挂在客厅电视或旧平板上。
- 说明文字收在底部玻璃胶囊里，照片铺满整面墙，没有黑边。

### 🔍 预览信息卡
- 日期、时间、地点、相机、焦段 / 光圈 / 快门 / ISO，一张毛玻璃卡片全看完；按 `I` 可以隐藏卡片只看照片。
- 地点由内置的**离线地名库**解析（137 个城市 / 景区），不联网、不调用任何外部服务。
- 支持键盘方向键、`Esc` 和手机左右滑动切换。

### 🧹 相册管理，不破坏美感
- 重命名与删除收在同一个「⋯」菜单里，相册卡片和详情页共用一套。
- **删除不会真的抹掉照片**：文件夹只是被改名移进 `.mira-trash/`，随时可以移回来。
- **重命名只改文件夹名**并迁移缓存，不搬文件、不用重新整理。

### 📱 Android App
- 支持 Android 10 及以上，安装包约 2 MB；只申请网络权限，不需要存储、定位、相机。
- 打开自动发现局域网里的 Mira，点一下就连上；也可以手动输入 `IP:端口`。
- 手机、平板、横屏、竖屏、分屏都自适应：平板保留侧边栏，手机用底部标签栏，手机横屏有专门的紧凑布局。
- 上传走系统照片选择器，下载原图交给系统下载管理器，相框模式是真全屏。
- 下载：[Releases](https://github.com/kagurazakasenne/mira/releases) · 说明：[android/README.md](android/README.md)

### 🔌 端口想改就改，改完立刻生效
- 「设置 → 服务端口」填一个 1–65535 的端口号保存，写进索引，重启后依然有效。
- 直接运行时服务当场换端口，网页与 App 引导你重新连上；Docker 映射模式下局域网发现立刻改报新端口，Android App 不用重装。
- 映射模式下容器内监听端口仍由 Docker 决定，改宿主机端口记得同步 `docker-compose.yml` 的 `ports`。

### 🔒 自己的照片，只放在自己家里
- 没有账号、没有云端、没有遥测，运行时不访问任何外部地址。
- 容器以只读根文件系统 + 非 root 用户运行，权限最小化。
- 索引原子写入（临时文件 + `fsync` + 改名），断电也不会留下半个 JSON。
- 仅支持常见位图（JPG / PNG / WebP / GIF / BMP / TIFF），不支持 HEIC、RAW 与视频。

### 📦 一个文件，好部署
- Go 单二进制，React 前端构建后直接内嵌，不需要额外的数据库或缓存服务。
- 一条 `docker compose up -d --build` 就能跑起来；备份只需要拷走 `data/index.json`。

## 截图

| 预览信息卡 | 相册 | 时间线 |
| --- | --- | --- |
| ![预览](docs/screenshots/02-lightbox.png) | ![相册](docs/screenshots/05-album-detail.png) | ![时间](docs/screenshots/08-time.png) |

| 地点 | 上传 | 深色照片墙 |
| --- | --- | --- |
| ![地点](docs/screenshots/09-locations.png) | ![上传](docs/screenshots/07-upload-modal.png) | ![深色](docs/screenshots/15-wall-dark.png) |

| 手机竖屏 | 平板竖屏 | 手机横屏 |
| --- | --- | --- |
| ![手机](docs/screenshots/18-mobile-wall.png) | ![平板](docs/screenshots/35-tablet-portrait-wall.png) | ![手机横屏](docs/screenshots/37-phone-landscape-wall.png) |

更多截图见 [`docs/screenshots/`](docs/screenshots/)（共 39 张）。

## 快速开始

需要 Docker 与 Docker Compose。准备好两个目录：固态盘上的**数据目录**（索引 + 缓存）和机械盘上的**照片目录**。

```bash
git clone https://github.com/kagurazakasenne/mira.git
cd mira

# 直接拉取预构建镜像（多架构：amd64 / arm64）；想本地构建就换成 up -d --build
MIRA_DATA=/你的固态盘/mira/data MIRA_PHOTOS=/你的机械盘/照片 docker compose up -d
```

浏览器打开 `http://<NAS 地址>:8686`，第一次进入点 **「开始整理照片库」**，等进度走完，首页就是照片墙。

不想克隆仓库也可以直接跑镜像：

```bash
docker run -d --name mira --restart unless-stopped \
  -p 8686:8080 -p 47899:47899/udp \
  -e MIRA_DISCOVERY_HTTP_PORT=8686 \
  -v /你的固态盘/mira/data:/data \
  -v /你的机械盘/照片:/photos \
  ghcr.io/kagurazakasenne/mira:1.1.0
```

- 镜像地址：`ghcr.io/kagurazakasenne/mira:1.1.0`（同时提供 `latest` 标签，amd64 / arm64 双架构）；Release 里也附了一份 `docker load` 用的离线镜像包 `mira-1.1.0-docker-amd64.tar.gz`。
- 不设置环境变量时默认使用当前目录下的 `./data` 和 `./photos`。
- 只浏览、不需要在网页里新建相册或上传时，照片目录可以只读挂载：`MIRA_PHOTOS=/你的机械盘/照片:ro`。
- 国内网络构建时可以指定镜像源：
  `GOPROXY=https://goproxy.cn,direct NPM_REGISTRY=https://registry.npmmirror.com docker compose up -d --build`
- 想用第二个照片库（比如备份盘），取消 `docker-compose.yml` 里 `/photos2` 那一行的注释，再在「设置 → 照片库位置」里添加容器内路径 `/photos2`。

## Android App

从 [Releases](https://github.com/kagurazakasenne/mira/releases) 下载 `Mira-1.1.0-android.apk` 安装（Android 10+，约 2 MB）。

1. 手机 / 平板和运行 Mira 的设备连同一个 Wi-Fi。
2. 打开 App，会自动搜索局域网里的服务器（约 2 秒），点一下即可连接。
3. 没搜到就在「或手动输入地址」里填 `192.168.1.10:8686`（省略 `http://` 和端口也行，默认端口 `8686`）。

服务器端的 `docker-compose.yml` 已经映射了发现端口 `47899/udp` 并设置 `MIRA_DISCOVERY_HTTP_PORT: "8686"`。想换端口，直接在网页「设置 → 服务端口」里改：App 的自动发现会立刻报告新端口；如果你是通过 Docker 端口映射部署的，再把 `docker-compose.yml` 里的 `ports` 同步改成同一个端口并重建容器即可。不想开 UDP 端口也没关系，App 仍然可以手动输入地址连接。

## 配置项

所有配置都能用环境变量覆盖，常用的几个：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `MIRA_DATA` | `./data` | Compose 用：固态盘上的数据目录（索引 + 缓存） |
| `MIRA_PHOTOS` | `./photos` | Compose 用：机械盘上的照片目录，末尾加 `:ro` 可只读挂载 |
| `TZ` | `Asia/Shanghai` | 时区，影响时间线分组与预览卡上的日期 |
| `WALL_INTERVAL_SEC` | `120` | 照片墙默认轮换间隔（120–3600 秒），之后可在设置页调整 |
| `MIRA_SERVER_NAME` | 主机名 | 服务器显示名，App 发现列表与设置页里会用到 |
| `MIRA_DISCOVERY` | `1` | 设为 `0` 关闭局域网发现（UDP 47899） |
| `MIRA_DISCOVERY_HTTP_PORT` | 同 `PORT` | 告诉 App 的对外 HTTP 端口；Docker 映射 `8686:8080` 时填 `8686`。设置页保存过「服务端口」后以保存值为准 |
| `SCAN_WORKERS` | `2` | 整理时的并发解码数，机械盘建议 1–2 |

网页「设置 → 服务端口」里保存的端口同样持久化在 `index.json` 里，取值 1–65535，优先级高于 `MIRA_DISCOVERY_HTTP_PORT`。

完整配置项、接口列表与实现细节见 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)。

## 文档

- 📘 [使用手册（PDF）](docs/Mira·弥光相册-使用手册.pdf)：每个页面的用法、截图与常见问题
- 🛠 [开发与技术说明](docs/DEVELOPMENT.md)：架构、磁盘分工、接口、配置项、调试记录
- 📱 [Android App 说明](android/README.md)：源码结构、构建方式、实现细节
- 🚀 [Releases](https://github.com/kagurazakasenne/mira/releases)：安装包、手册与更新日志

## 从源码构建

```bash
# 后端：先把前端构建到 internal/web/dist（Go 二进制通过 embed 内嵌）
cd web && npm ci && npm run build && rm -rf ../internal/web/dist && cp -r dist ../internal/web/dist && cd ..
go test ./...
go build -o mira ./cmd/mira

# Android（需要 JDK 17+ 与 Android SDK 35）
cd android
./gradlew :app:testReleaseUnitTest
./gradlew :app:assembleRelease
```

## 许可

[MIT](LICENSE) © 2026 Kagurazakasenne
