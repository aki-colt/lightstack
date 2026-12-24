# 光栈 Lightstack

[English](README.md)

光栈是个人媒体库。你可以在电脑上看视频、读小说，也可以从另一台设备继续上次的进度。原生桌面和浏览器共用一套 MyGo 界面，Go 服务端可在没有桌面环境的系统上独立运行。

**开发预览版。** 首批支持 MP4、UTF-8 TXT、收藏夹和进度。请用独立测试目录和空数据库体验。旧版仍作为功能验收基线，当前版本尚不能导入旧库或替换原安装。

## 构建

使用 Go 1.27.5，在仓库根目录执行以下命令。

```sh
go mod verify
go test ./...
go vet ./...
go run ./cmd/bundle
```

进入新建的 `out/lightstack-<os>-<arch>`。每次构建需使用未占用的输出目录。可加 `-os linux -arch amd64` 等参数指定目标平台。请保留 server 旁的 web 目录。桌面播放需要系统解码支持，浏览器需要 WebGL2 和对应视频编码支持。无头服务无需图形环境或播放器。

## 本机使用

在 Windows 的发行包目录打开 PowerShell。先建目录，放入有权使用的测试文件，再启动桌面客户端。

```powershell
New-Item -ItemType Directory -Path .\Media
.\desktop.exe -media .\Media -state .\local.db
```

Linux 和 macOS 请使用 `./desktop` 和 `./server`，参数相同。本机模式可离线使用。播放时会在随机回环端口临时向系统解码器提供选中的影片。

## 浏览器和远程桌面

临时测试可在 PowerShell 生成独立密钥。启动服务前请私下向登录者提供 `$access` 的值，长期运行请使用密钥管理工具。不要将密钥提交到仓库。

```powershell
$access = [guid]::NewGuid().ToString("N")
$env:LIGHTSTACK_ACCOUNTS = @{viewer = $access} | ConvertTo-Json -Compress
try {
    .\server.exe -media .\Media -state .\service.db
} finally {
    Remove-Item Env:LIGHTSTACK_ACCOUNTS
}
```

打开[浏览器客户端](http://127.0.0.1:8174/)，或运行 `.\desktop.exe -server http://127.0.0.1:8174`。输入账号 `viewer` 和生成的密钥。会话在 12 小时后或服务重启时失效。每个账号均可读取该目录内所有已索引作品。进度、收藏和排序跟随服务端账号，列表密度按设备保存。在另一端打开同一作品后，进度写入权会转到新设备。

默认仅监听回环地址。在可信内网使用时，提供 `-listen 主机:端口 -cert certificate.pem -key private.pem`，用受信任证书通过 HTTPS 连接。密钥、数据库和插件管理目录均须与媒体目录分开。请勿将预览版暴露到公网。

在二级路径运行时，可给服务加上 `-base-path /apps/library/`，打开[子路径客户端](http://127.0.0.1:8174/apps/library/)，或用 `desktop -server` 连接同一地址。反向代理需保留路径前缀和原始主机名。请使用 TLS 回源，或由可信代理强制为会话 Cookie 添加 Secure 标记。Cookie 路径无法隔离同源脚本，若其他应用不受信任，请分配独立域名。

## 媒体和数据

- 启动时递归扫描目录并计算文件摘要。大型库首次启动可能较慢。新增或替换文件后请重启。刷新只重新读取当前索引。文件内容或相对路径变化时会生成新版本。
- `Film.mp4` 对应纯文本字幕 `Film.vtt`。可选弹幕文件 `Film.mp4.danmaku.json` 包含影片的小写 `sha256` 和 `comments` 数组，每条记录用整数 `ms` 表示毫秒时间，用 `text` 表示纯文本。TXT 上限为 8 MiB。
- 默认使用 SQLite。服务端可选 `-db postgres` 或 `-db mariadb`，通过 `LIGHTSTACK_DSN` 分别提供专用数据库的 pgx 连接串或 MySQL 驱动 DSN。升级前请备份，回滚时停服并恢复同一版本的数据库快照和程序。
- [收藏夹插件](internal/extensions/README.md)演示宿主控件、受限逻辑、管理员热更新和回滚。当前包尚未接入 Lua 来源、通用界面插件和市场。

## 开发验证

[验收标准](docs/PRD.md)和[架构设计](openspec/changes/native-desktop-server/proposal.md)列出了当前能力与后续目标。将 `LIGHTSTACK_TEST_POSTGRES` 和 `LIGHTSTACK_TEST_MARIADB` 指向独立临时库，再运行 `go test -count=1 -v ./internal/store` 可执行网络数据库测试。未配置的引擎会跳过。

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
