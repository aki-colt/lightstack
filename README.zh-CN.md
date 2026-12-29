<img src="web/lightstack.svg" width="68" height="68" alt="">

# LightStack

[English](README.md) · 开发预览版

在电脑上离线使用个人媒体库，或在家里运行无头服务，从浏览器和原生客户端继续上次的观看与阅读。两端共用一套 MyGo 界面，支持简体中文和英语。

- 在原始目录管理文件，按标题、作者和标签找作品。加入多个收藏夹也只保留一份原件。
- 播放影音，浏览图片，阅读 TXT、文字 EPUB 和 CBZ。进度按账号保存。
- 家庭成员可共同整理收藏夹，查看彼此的书签。只有作者能修改自己的书签。

**选组件**　Client 自带桌面和 CLI，可完全离线，也可连接远程服务。Server 只带无头服务与网页。两者都需要时选 Both。安装不会自动启动服务。

[安装与 PATH](docs/operations/install.md) · [CLI 命令和覆盖范围](docs/user/cli.md)

视频详情和播放器可切换同目录 ASS 或 WebVTT 字幕。[查看字幕使用说明与限制](docs/user/guide.zh-CN.md)。

## 从源码构建

在仓库根目录使用 Go 1.27.5。每次构建需要新的输出目录。

```sh
go run ./cmd/bundle -component both
```

进入 `out/lightstack-<os>-<arch>`，保留 `server` 旁的 `web/`。目标为 macOS、Linux 和 Windows 的 amd64、arm64。实际播放取决于系统和浏览器解码器，画布读屏支持有限。

## 本机桌面

在包目录用 Bash 运行。请从新的测试目录开始，可先放入一本 UTF-8 文本书。

```bash
mkdir -p Media
./desktop -media ./Media -state ./local.db
```

Windows PowerShell 使用 `mkdir Media` 和 `.\desktop.exe -media .\Media -state .\local.db`。

关闭桌面后，可用同一份本机库运行以下命令。Client 可选注册 PATH。Windows 安装器默认勾选，直接更新当前用户的 PATH，无需调整 PowerShell 执行策略。便携包与 macOS 可运行随包的注册脚本。重开终端后执行 `lightstack --help` 验证。

```sh
./lightstack --version
./lightstack --json --media ./Media --state ./local.db library list
```

## 无头服务与浏览器

首次在包目录用 Bash 创建账号。将私有配置和数据库放在仓库与媒体目录之外。

```bash
state="$HOME/.lightstack-preview"
mkdir -p Media
if mkdir -m 700 "$state"; then
  (
    read -rs -p 'Password: ' password || exit 1
    printf '\n'
    printf '%s' "$password" | ./server create-account viewer "$state/viewer.json"
  )
fi
LIGHTSTACK_ACCOUNTS="$(cat "$state/viewer.json")" ./server -media ./Media -state "$state/server.db"
```

打开 [浏览器客户端](http://127.0.0.1:8174/)，用 `viewer` 和刚设置的密码登录。也可用 `./desktop -server http://127.0.0.1:8174` 连接。重启时沿用原账号文件。默认只监听回环地址，未启用外部来源或服务器上传。所有账号可读库内媒体，请勿开放公网。

## 文档与贡献

[使用指南](docs/user/guide.zh-CN.md) · [Windows、存储、扫描与升级](docs/operations/server.zh-CN.md) · [开发与验收](docs/development/README.md) · [架构](docs/architecture/README.md)

贡献前请先写验收用例，再运行 `go test ./...` 和 `go vet ./...`。只提交可公开的测试数据。

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [第三方许可](third_party/notices/THIRD-PARTY.txt)
