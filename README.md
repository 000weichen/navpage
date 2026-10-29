# NavPage · 轻量自托管导航页

单个 Docker 容器、单个 JSON 数据文件的个人导航页。Go 后端 + Vue 3 前端，前端编译后嵌入二进制，镜像约 10MB，空闲内存约 15–30MB，支持 amd64 / arm64。

## 功能

- 分组管理：侧边栏切换、拖拽排序、emoji 或内置图标、私密分组；侧边栏可收起，手机上为抽屉
- 书签：外网 / 内网双地址、描述、标签、新标签页、私密、拖拽排序，拖到侧边栏分组上即可跨组移动。每个书签最多 8 个标签、每个不超过 16 个字符；搜索框下方可多选标签（包含任一即显示），并与搜索结果叠加。旧数据没有标签时视为空数组
- 图标：服务端自动抓取（页面 icon、manifest、favicon.ico → 第三方服务 → 首字母兜底）并缓存到本地，也可上传或填写链接
- 外观：浅色 / 深色 / 跟随系统、主题色、毛玻璃 / 实色 / 透明卡片、透明度、圆角、图标大小、列数、文字颜色。保留原有预设，并增加「清透冰蓝」「夜深墨青」；空数据首次启动默认使用清透冰蓝。这两套在设置里会提示推荐的背景类型
- 背景：必应每日壁纸、上传图片、图片链接、纯色、渐变，可调模糊度与遮罩
- 搜索：多搜索引擎切换、自定义引擎、本地书签实时匹配；`/` 聚焦搜索，`Ctrl+K` 快速跳转
- 小组件：时钟、日期、一言、天气（Open-Meteo 免费 / 和风天气，Key 只保存在服务端）
- 内外网：按访问地址自动选择内网或外网地址，也可按设备手动切换
- 在线状态：后台每 5 分钟检测，离线的书签变灰并在分组标题显示“N 个离线”（仅管理员可见）；可配置 Webhook 离线通知（Bark、Telegram、ntfy 等）
- 最近常用：根据每台设备自己的点击记录（按时间衰减），在书签上方列出最常打开的；`Ctrl+K` 不输入时也按使用频率排序
- 搜索：支持拼音全拼和首字母（`blbl` 找到“哔哩哔哩”），拼音库按需加载
- 编辑模式：拖拽排序，勾选书签后批量移动、设为私密、开关在线检测、删除；删除可在 6 秒内撤销
- 书签体检：找出标题是 HTTP 状态 / 报错页 / 容器 ID / 纯地址的书签、重复书签和离线书签，就地修复
- 导入导出：JSON 备份恢复（合并或覆盖），导入 Chrome / Edge / Firefox 书签 HTML；每天自动快照，导入前自动快照
- 服务发现：扫描局域网网段识别常见服务（Jellyfin、群晖、OpenWrt、Home Assistant 等 60+ 指纹），自动过滤无意义标题、标出重复，可按服务类型自动分组；可选读取 Docker 容器端口

## 快速开始

```bash
git clone <本仓库> navpage && cd navpage
cp .env.example .env          # 编辑 .env，设置 ADMIN_PASSWORD
mkdir -p data && sudo chown 1000:1000 data   # 容器以 UID 1000 运行
docker compose up -d --build
```

打开 `http://服务器IP:3000`。访客只能浏览公开内容，点击右上角登录后可编辑。

国内网络构建较慢时，在 `.env` 中加上镜像源；端口被占用时用 `NAVPAGE_PORT` 修改宿主机端口：

```bash
NPM_REGISTRY=https://registry.npmmirror.com
GOPROXY=https://goproxy.cn,direct
NAVPAGE_PORT=3080
```

更新版本：替换源码后执行 `docker compose up -d --build`，数据保存在 `./data`，不受影响。

> 安全提示：服务会对外提供只读页面，所有写操作依赖管理员密码保护。公网部署请使用足够长的随机密码，并放在 HTTPS 反向代理之后（同时设置 `COOKIE_SECURE=true`）。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `ADMIN_PASSWORD` | （必填） | 管理员密码，未设置时拒绝启动；修改后旧登录全部失效 |
| `PORT` | `3000` | 监听端口 |
| `DATA_DIR` | `/data` | 数据目录 |
| `TZ` | `Asia/Shanghai` | 时区（影响必应壁纸换图时间） |
| `COOKIE_SECURE` | `false` | 设为 `true` 时会话 Cookie 始终带 Secure（只能通过 HTTPS 登录）。保持 `false` 并开启 `TRUST_PROXY` 时，经 HTTPS 代理（`X-Forwarded-Proto: https`）的请求会自动带 Secure，局域网 HTTP 访问仍可登录 |
| `TRUST_PROXY` | `false` | 位于反向代理后时设为 `true`，登录限流使用 `X-Forwarded-For` 中的真实 IP，并根据 `X-Forwarded-Proto` 判断是否 HTTPS。直接暴露端口时不要开启，否则请求头可被伪造 |
| `ENABLE_DOCKER_DISCOVERY` | `false` | 开启 Docker 容器发现 |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Docker API 地址，支持 `tcp://docker-socket-proxy:2375` |
| `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` | | 抓取图标、壁纸、天气时使用的代理（标准 Go 代理变量） |

## 数据与备份

```
data/
├── data.json        分组、书签、设置（每次写入先写临时文件再原子替换）
├── data.json.bak    上一个版本，主文件损坏时自动从这里恢复
├── backups/         自动快照：daily-YYYYMMDD.json（保留 7 天）、pre-import-*.json（每次导入前，保留 5 份）
├── secrets.json     会话密钥、和风天气 Key、离线通知地址（权限 600，任何接口都不返回）
├── uploads/         上传的图标和背景
├── icons/           自动获取的图标缓存
└── cache/bing/      必应壁纸缓存
```

- 完整备份：停止容器后复制整个 `data` 目录
- 日常备份：设置 → 数据 → 导出 JSON（不含上传文件和 Key，包含书签标签）。在新实例导入后，自动图标会重新获取。旧备份没有 `tags` 字段时，导入后标签为空
- 误操作恢复：设置 → 数据 → 选择备份文件，选 `backups/` 里对应日期的快照，用“覆盖”方式导入

## 离线通知

设置 → 网络 → 离线通知，填写 Webhook 地址。开启了在线检测的书签连续两次检测失败（约 10 分钟）时通知，恢复后再通知一次。

- 地址中带 `{title}` / `{text}` 占位符时发 GET 请求，例如 Bark：`https://api.day.app/<Key>/{title}/{text}`，Telegram：`https://api.telegram.org/bot<Token>/sendMessage?chat_id=<ID>&text={text}`
- ntfy（地址包含 `ntfy`）：POST 纯文本
- 其他地址：POST JSON `{"title","text","content"}`
- 使用坐标定位天气时，地名通过 OpenStreetMap Nominatim 反查（坐标同时也会发给 Open-Meteo）；查询失败只影响显示的地名

## 反向代理示例

Nginx：

```nginx
server {
    listen 443 ssl;
    server_name nav.example.com;
    # ssl_certificate ...;
    client_max_body_size 20m;   # 上传背景 / 导入备份
    location / {
        proxy_pass http://127.0.0.1:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Caddy：

```
nav.example.com {
    reverse_proxy 127.0.0.1:3000
}
```

使用反向代理时设置 `COOKIE_SECURE=true` 和 `TRUST_PROXY=true`，并让容器端口只监听本机，例如 `127.0.0.1:3000:3000`。

## 内外网地址

书签可以同时填写外网地址和内网地址：

- 自动模式（默认）：通过内网 IP、`localhost`、`.lan` / `.local` 等域名访问导航页时打开内网地址，否则打开外网地址。在内网也使用域名访问时，在设置 → 网络里把该域名加入“视为内网的访问域名”
- 顶栏的网络按钮可以为当前设备单独切换：自动 → 内网 → 外网
- 访客永远看不到内网地址；只有内网地址的书签不会展示给访客

## 局域网扫描

顶栏雷达按钮 → 填写网段（如 `192.168.1.0/24`，最大 `/22`）和端口 → 开始扫描 → 勾选结果添加到分组。

- 默认的 bridge 网络下，容器看不到宿主机网卡，无法自动识别网段，需要手动填写；但容器访问局域网 IP 是正常的，扫描本身不受影响
- 在 Linux 上使用 `network_mode: host` 时会自动列出局域网网段
- 只扫描你自己的网络

### Docker 容器发现（可选）

列出本机容器映射出的端口，一键添加。挂载 `docker.sock` 等同于把宿主机 root 权限交给容器，推荐通过 [docker-socket-proxy](https://github.com/Tecnativa/docker-socket-proxy) 只开放只读的容器列表接口（`docker-compose.yml` 中有注释示例）：

```yaml
environment:
  ENABLE_DOCKER_DISCOVERY: "true"
  DOCKER_HOST: tcp://docker-socket-proxy:2375
```

容器可以加标签自定义：`navpage.name=我的网盘`、`navpage.url=https://pan.example.com`。

## 构建多架构镜像

```bash
# 构建 linux/amd64 + linux/arm64，导出为 OCI 包 build/navpage-<版本>.tar
./scripts/buildx.sh
# 构建并推送到镜像仓库
IMAGE=ghcr.io/<你>/navpage PUSH=true ./scripts/buildx.sh
# 只构建本机架构并加载到本地
PLATFORMS=linux/amd64 LOAD=true ./scripts/buildx.sh
```

Windows 使用 `.\scripts\buildx.ps1 [-Image ...] [-Push] [-Load] [-Platforms ...]`。

前端在构建机原生架构上编译，Go 交叉编译，不需要 QEMU 模拟，arm64 镜像构建速度与 amd64 相同。

## 本地开发

需要 Go 1.24+ 和 Node.js 20.19+ / 22.12+。

```bash
# 后端（数据写入 ./data）
ADMIN_PASSWORD=dev DATA_DIR=./data go run ./cmd/navpage
# 前端（另开终端，http://localhost:5173，/api 自动代理到 :3000）
cd web && npm install && npm run dev
```

```bash
go test ./...              # 后端测试
cd web && npm test         # 前端测试
cd web && npm run build    # 构建前端到 internal/webui/dist，再 go build 即可得到单文件程序
```

目录结构：

```
cmd/navpage/        入口（serve / healthcheck / version）
internal/api/       HTTP 路由与处理函数
internal/store/     数据模型、JSON 持久化、校验、迁移
internal/auth/      密码登录、HMAC 会话、登录限流
internal/icon/      网页元信息与图标抓取
internal/bing/      必应壁纸缓存
internal/weather/   Open-Meteo / 和风天气
internal/status/    在线状态检测
internal/scan/      局域网扫描与服务指纹
internal/dockerdisc/ Docker 容器发现
internal/importer/  浏览器书签导入
internal/webui/     嵌入前端构建产物
web/                Vue 3 + Vite 前端
```
