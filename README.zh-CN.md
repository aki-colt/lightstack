# 光栈 Lightstack

[English](README.md)

光栈是个人媒体库。你可以在电脑上看视频、读小说，也可以从另一台设备继续上次的进度。原生桌面和浏览器共用一套 MyGo 界面，Go 服务端可在没有桌面环境的系统上独立运行。

**开发预览版。** 已支持上传、JPEG、PNG 单图、MP4、UTF-8 TXT、文字 EPUB、CBZ 漫画、命名书签、收藏夹和进度。请用独立测试目录和空数据库体验。旧版仍作为功能验收基线，当前版本尚不能导入旧库或替换原安装。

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

## 上传作品

在使用持久化数据库的本机客户端，打开资源库，点击「上传」。要在服务器启用上传，先在媒体目录里创建 Books 子目录，再将上例中的服务启动命令换成下面这一行。

```powershell
.\server.exe -media .\Media -state .\service.db -upload-to Library=. -upload-to Books=Books -uploader viewer
```

- 服务器默认关闭上传。配置存放位置和可上传账号后才显示入口。两个参数均可重复指定。存放位置由显示名称和媒体根目录下已有的相对路径组成，使用正斜杠，避开隐藏目录与链接。本机默认存到媒体根目录，也可用 `-upload-to` 指定位置。
- 选择一部作品，或选择 2–512 张 JPEG、PNG 图片，按文件选择器返回的顺序合成一部 CBZ 漫画。选择存放位置，确认标题，填写用逗号分隔的收藏夹名称。展开「填写更多资料」可填作者、年份、别名、标签和简介。点「上传并入库」后，库内账号均可看见该作品和资料，收藏夹仅本人可见。
- 单次上限为非分片、自包含 MP4 4 GiB，UTF-8 TXT 或单张 JPEG、PNG 8 MiB，文字 EPUB 64 MiB，CBZ 或多图打包后 128 MiB。图片还需符合下文的尺寸限制。服务端检查文件结构，不转码，实际播放取决于设备解码能力。每次仅处理一项导入，请求最长 30 分钟。
- 系统将文件复制到所选位置的 `.lightstack-uploads` 目录，用随机名称保存，原件保持不动。请一起备份这些目录和对应数据库，恢复时保持媒体根目录绝对路径不变。上传中断后，先检查资料库再重新选文件。意外断电可能留下未入库的隐藏文件。已入库文件丢失或被替换后，需恢复原件并重启复核。Windows 会刷新文件内容，目录本身没有单独同步。

## 阅读和书签

在阅读器或播放器中点击「添加书签」，记录当前页或暂停时的视频位置。点「书签」即可跳转、编辑名称和描述，或确认删除。编辑不会移动位置，删除不会清除自动进度。每个账号对每部作品的每个版本可保存 200 条书签，名称最多 80 字，描述最多 500 字。视频书签需要能从 MP4 读取影片时长。

- EPUB 按书脊顺序提取未加密的 UTF-8 XHTML 线性正文。压缩包及声明展开总量各限 64 MiB，最多 2,048 项，正文最多 8 MiB。暂不还原复杂排版、内嵌音视频和固定版式。
- CBZ 按文件名自然排序显示 JPEG 或 PNG。普通单卷 ZIP 文件最多 512 MiB、4,096 项，中央目录最多 512 KiB。单页最多 8 MiB、1,200 万像素，宽高均不超过 8,192 像素。
- 启动前请为预览版数据库创建一致性快照。本版会将数据库升级到第 6 版。删除书签后仍保留仅含标识符的操作回执，防止延迟重试重新创建书签。旧 React 版的资料仍需单独迁移。

## 媒体和数据

- 启动时递归扫描目录并计算文件摘要。大型库首次启动可能较慢。从应用外新增或替换文件后请重启。刷新只重新读取当前索引。文件内容或相对路径变化时会生成新版本。
- `Film.mp4` 对应纯文本字幕 `Film.vtt`。可选弹幕文件 `Film.mp4.danmaku.json` 包含影片的小写 `sha256` 和 `comments` 数组，每条记录用整数 `ms` 表示毫秒时间，用 `text` 表示纯文本。TXT 上限为 8 MiB。
- 默认使用 SQLite。服务端可选 `-db postgres` 或 `-db mariadb`，通过 `LIGHTSTACK_DSN` 分别提供专用数据库的 pgx 连接串或 MySQL 驱动 DSN。升级前请备份，回滚时停服并恢复同一版本的数据库快照和程序。
- [收藏夹插件](internal/extensions/README.md)演示宿主控件、受限逻辑、管理员热更新和回滚。当前包尚未接入 Lua 来源、通用界面插件和市场。

## 开发验证

[验收标准](docs/PRD.md)和[架构设计](openspec/changes/native-desktop-server/proposal.md)列出了当前能力与后续目标。将 `LIGHTSTACK_TEST_POSTGRES` 和 `LIGHTSTACK_TEST_MARIADB` 指向独立临时库，再运行 `go test -count=1 -v ./internal/store` 可执行网络数据库测试。未配置的引擎会跳过。

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
