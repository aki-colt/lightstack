# 服务与存储

[安装指南](install.md) · [使用指南](../user/guide.zh-CN.md) · [离线转移](transfer.zh-CN.md)

请在仓库外的私有目录中运行。示例使用新的媒体目录，本机和服务端各用独立数据库。

## 本机使用

在 Windows 的发行包目录打开 PowerShell。先建目录，放入有权使用的测试文件，再启动桌面客户端。

```powershell
New-Item -ItemType Directory -Path .\Media
.\desktop.exe -media .\Media -state .\local.db
```

在 Linux 和 macOS 上，进入 Client 解压目录，执行以下命令。可以把 `./Media` 换成已有的媒体目录，也可以把文件放进新建的目录。

```sh
mkdir -p ./Media
./desktop -media ./Media -state ./local.db
```

本机模式可离线使用。播放时会在随机回环端口临时向系统解码器提供选中的影片。

在桌面端打开「设置 → 切换资料库」，输入包含挂载子路径的完整 HTTPS 地址，点击「检查连接」，核对地址和实例编号后选择「连接此服务器」。用 `-server` 启动会自动检查。仅本机回环允许使用 HTTP。「返回本机库」会重新打开启动时的本地库，直接远程启动时则打开默认本机库。切换会保留已记住的设备，需要撤销时请先退出。浏览器始终使用当前站点。

桌面端在携带凭据请求前会先匿名核对服务实例和接口版本。服务器身份仍由 TLS 保障。复制数据库且保留同一库和挂载路径的副本会沿用原实例编号。原生端的设备凭据与外观设置按实例隔离，旧预览版用户需要重新登录一次。

## 浏览器和远程桌面

登录框中的「访问密钥」就是账号密码。密码非空即可，单个字符也能使用，空格会保留。短密码更容易被猜中，建议使用较长且独立的密码。登录请求沿用原有 8 KiB 上限，包含 JSON 字段。密码长度与 AES 密钥长度无关。

长期运行时，建议在媒体目录外、仅本人可访问的目录里生成私有账号文件。以下命令使用 Bash，通过标准输入读取一行 UTF-8 密码，拒绝覆盖已有文件。

```bash
read -r -s -p '新密码: ' password
printf '\n'
printf '%s' "$password" | ./server create-account viewer ./viewer.json
unset password
LIGHTSTACK_ACCOUNTS="$(cat ./viewer.json)" ./server -media ./Media -state ./service.db
```

账号文件包含加盐的 Argon2id 密码验证值和独立随机生成的设备签名密钥。请妥善保管，重启时沿用同一文件。修改密码时生成新文件并用它重启，之前记住该账号的设备需要重新登录。旧版 JSON 字符串账号仍可使用，沿用原有设备签名，配置值须按明文密码保管。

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

打开[浏览器客户端](http://127.0.0.1:8174/)，或运行 `.\desktop.exe -server http://127.0.0.1:8174`。输入账号 `viewer` 和生成的密钥。普通会话在 12 小时后或服务重启时失效。每个账号均可读取该目录内所有已索引作品。进度、收藏和排序跟随服务端账号，列表密度按设备保存。在另一端打开同一作品后，进度写入权会转到新设备。

默认仅监听回环地址。在可信内网使用时，提供 `-listen 主机:端口 -cert certificate.pem -key private.pem`，用受信任证书通过 HTTPS 连接。密钥、数据库和插件管理目录均须与媒体目录分开。请勿将预览版暴露到公网。

在二级路径运行时，可给服务加上 `-base-path /apps/library/`，打开[子路径客户端](http://127.0.0.1:8174/apps/library/)，或用 `desktop -server` 连接同一地址。反向代理需保留路径前缀和原始主机名。请使用 TLS 回源，或由可信代理强制为会话 Cookie 添加 Secure 标记。Cookie 路径无法隔离同源脚本，若其他应用不受信任，请分配独立域名。

## 数据库与升级

- 默认使用 SQLite。服务端可选 `-db postgres` 或 `-db mariadb`，通过 `LIGHTSTACK_DSN` 分别提供专用数据库的 pgx 连接串或 MySQL 驱动 DSN。

第 17 版数据库新增家庭与邀请，第 18 版新增各账号的字幕选择。升级前停服，保留程序、网页资源、配置、媒体及一致的数据库快照，包括 SQLite 日志文件。回滚时整套还原。快照后的改动可能丢失。

## 扫描与存储

启动时用可重复的 `-scan-tree 名称=目录` 授予可选范围。本机桌面使用同一参数。服务端还需指定管理账号，例如在上面配置账号后使用以下命令。

```powershell
.\server.exe -media .\Media -state .\service.db -scan-tree Archive=D:\Archive -folder-manager viewer -uploader viewer
```

进入「设置 → 扫描与存储 → 添加扫描目录」。从逻辑根目录选择挂载位置，可逐层进入、返回上一级、选择当前目录。最多可添加 32 个互不重叠的目录。勾选「同时用作上传位置」后，获准上传的账号可以选择此位置，无须另设 `-upload-to`。所有账号都能阅读扫描到的内容。请只授权专用媒体目录，与主库、数据库、密钥和插件目录分开。

主目录由 `-media` 固定，用于识别资料库。附加目录可更换、停止接收上传或移出扫描。移出不会删除任何文件、收藏、进度或书签。重新添加同一位置可恢复关联。重启时会核对位置和目录身份，离线或换盘时不会把上传转到其他目录。整盘重新挂载后请重启服务，确认更换磁盘时先移出再重新添加。请勿在扫描中更换磁盘。

### 管理共享资料库

服务端支持预选多个只读导入目录和可写存储目录。先创建各个目录，将固定资料库、数据库和上传目录分开。使用上面的示例账号时，可在服务启动命令后追加这些参数。

```sh
-watch-tree Video=/mnt/library/video -watch-tree Audio=/mnt/library/audio -storage-tree Inbox=/srv/library/inbox -folder-manager viewer -uploader viewer
```

- 首个可写存储目录默认作为主存储。初始选择只在还没有保存过目录配置时生效。可用 `-scan-tree` 增加备选位置。管理账号可调整选择、手动扫描。新建子目录还需上传权限。只读目录始终禁止上传。
- 原始目录按需读取硬盘当前层级。数据库保存媒体文件的识别信息和作品关联，不复制物理目录树。最多并行检查两个根目录，重读取任务一次一个。网页点「刷新」查看最新结果。
- 服务启动时检查一次，之后使用 macOS 的 kqueue、Linux 的 inotify 和 Windows 目录变更通知。默认每 **10 分钟**兜底核对一次。可在服务启动参数中加入 `-scan-interval 20m` 或 `-scan-interval 1h`，使用 Go 时长格式，至少 1 秒且为整秒。设置页显示当前值。目录变化和等待写入完成的文件可提前触发检查。
- macOS、Linux、Windows 分别最多同时监听 48、4096、60 个已访问目录。超出数量、系统通知不可用或存储未报告事件时，由定时核对补漏。
- 外部新增文件需要间隔至少 3 秒的两次稳定观察，且最后修改已满一分钟。临时文件和链接会跳过。已确认的移动及版本未变的缓存记录可立即复用。复制和替换需要单独检查。
- 第 16 版数据库增加文件索引。为保留原作品 ID，旧库首次兼容检查仍可能完整读取已有视频。此后能可靠识别文件身份的受监控目录对新增视频只做格式检查，无需解码或整片计算摘要。上传回执和绑定摘要的弹幕单独校验。重启后对比文件属性即可恢复未变的作品。升级前请备份。
- 在「原始目录」查看已入库文件的目录结构。管理者或上传者可在「资料 → 编辑资料」修正全库共享的资料，原文件保持不变。「收藏夹」支持新建空夹、嵌套、关联、改名、移动和移除单个关系。只有空夹可以删除。

要让其他设备写入的目录自动入库并同时接收上传，可用 `-watch-storage 名称=目录` 替换对应授权。每个物理目录只配置一种授权。例如 `-watch-storage Audio=/mnt/media/audio -watch-storage Video=/mnt/media/video -watch-storage Files=/mnt/media/files -folder-manager viewer -uploader viewer`。将 `-media` 指向单独的小型固定资料库。

首次配置可直接选择上述三个目录上传，无需另配收件目录。旧版 `.lightstack-uploads` 文件仍按原记录恢复。请连同数据库备份这些隐藏目录。已有文件留在原处。服务启动只打开监控目录，不遍历其内容。只读和可写监控目录都在后台建立内存索引，等待文件稳定时列表可能暂时为空，大文件校验也需要时间。请保留原有监控名称和路径，以便沿用版本标识。已有选择优先，如果目录原来仅扫描，请在设置中启用上传。

### 扫描日志

服务端向标准错误流输出逐行 JSON，按 `scan_id` 查看同一轮的 `scan.start`、各目录的 `scan.root` 和 `scan.finish`。长任务推进时每个目录最多每 30 秒输出一次 `scan.progress`。磁盘调用阻塞会推迟进度日志。日志仅记录目录代号。

重点看 `elapsed_ms`、`reused`、`pending`、`errors`、`db_rows` 和 `db_ms`。`read_bytes` 是扫描解析器请求的逻辑读取量，不含上传回执恢复、目录属性、播放等，也不等于物理读盘量。`video_probe_bytes` 为视频格式探测，`legacy_videos` 为兼容候选数，`video_hash_bytes` 为视频整片摘要读取量，`video_hash_ms` 累计已完成的摘要耗时。无变化且稳定的目录应为零读取、零索引写入。

## 上传位置

在使用持久化数据库的本机客户端，打开资源库，点击「上传」。要在服务器启用上传，先在媒体目录里创建 Books 子目录，再将上例中的服务启动命令换成下面这一行。

```powershell
.\server.exe -media .\Media -state .\service.db -upload-to Library=. -upload-to Books=Books -uploader viewer
```

- 服务器默认关闭上传。配置存放位置和可上传账号后才显示入口。两个参数均可重复指定。存放位置由显示名称和媒体根目录下已有的相对路径组成，使用正斜杠，避开隐藏目录与链接。本机默认存到媒体根目录，也可用 `-upload-to` 指定位置。

- 使用旧版固定 `-upload-to` 位置时，系统将文件复制到所选位置的 `.lightstack-uploads` 目录，用随机名称保存，原件保持不动。请一起备份这些目录和对应数据库，恢复时保持媒体根目录绝对路径不变。上传中断后，先检查资料库再重新选文件。意外断电可能留下未入库的隐藏文件。已入库文件丢失或被替换后，需恢复原件并重启复核。Windows 会刷新文件内容，目录本身没有单独同步。

## 固定资料库与扩展

- 固定的 `-media` 根目录需重启以识别外部变化。需增量检查时使用受监控目录。
- 音频支持导入可识别的 WAV、MP3、FLAC、M4A、AAC、OGG、OGA、Opus 文件。实际播放取决于设备解码能力。建议用 WAV 检查基本播放。
- 发布前可用 `server -check-extensions <dir>` 离线校验插件目录。此命令不会启动服务、安装或执行插件。
- [收藏夹插件](../../internal/extensions/README.md)演示宿主控件、受限逻辑、管理员热更新和回滚。[扩展配置](addons.zh-CN.md)介绍设备主题、受限来源包和 Lua 实例池。
