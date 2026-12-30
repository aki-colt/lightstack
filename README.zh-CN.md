<p align="center">
  <img src="./web/lightstack.svg" width="88" height="88" alt="LightStack" />
</p>

<h1 align="center">LightStack</h1>

<p align="center">
  <strong>为个人电脑和家庭 NAS 设计的媒体库</strong><br />
  <a href="./README.md">English</a> · 简体中文
</p>

<p align="center">
  <strong><a href="https://github.com/aki-colt/lightstack/releases/latest">下载 LightStack</a></strong> ·
  <a href="./docs/operations/install.md">安装指南</a> ·
  <a href="./docs/user/guide.zh-CN.md">使用指南</a>
</p>

用 LightStack 管理散落在不同目录里的视频、音乐、照片、漫画和电子书。保留原来的文件夹结构，同一部电影可以同时加入「周末片单」和「纪录片」，硬盘里只存一份。

## 在自己的电脑上用

**Client** 提供 Windows、macOS 和 Linux 原生桌面应用。[打开本机媒体目录](docs/operations/server.zh-CN.md#本机使用)就能离线使用，无需注册账号或启动服务。

- 看封面选作品，按标题或作者搜索，也可以组合多个标签，跨目录筛选。
- 看电影时切换 ASS 或 WebVTT 外挂字幕，也能听音乐、翻阅 CBZ 漫画，或阅读 TXT 和文字版 EPUB。
- 播放和阅读进度会自动保存。遇到想重温的镜头或书页，可以单独加个书签，写上名字和备注。

## 和家人一起用

在 NAS 或家里的电脑上运行 **Server**，选好要自动扫描的目录。以后放进去的媒体会自动入库。家人可以用桌面客户端连接，也可以直接用浏览器打开。

在笔记本上看到一半的电影，换到浏览器登录同一账号就能接着看。加入家庭后，大家可以一起整理收藏夹、查看彼此的书签，各自的观看和阅读进度互不影响。

[配置家庭服务器并连接设备](docs/operations/server.zh-CN.md)

## 用命令行和 AI Agent 整理

**Client** 自带 `lightstack` 命令行工具，支持 JSON 输出和固定的退出码。你可以让脚本或 AI Agent 在本机或家庭服务器上查找作品、补全资料、整理收藏夹。

想在本机库里搜索「Ocean」，先关闭桌面应用，再到 Client 解压目录下运行这条命令。媒体目录和数据库路径要和桌面端使用的一致。

```sh
./lightstack --json --media ./Media --state ./local.db library search Ocean
```

[CLI 命令与认证](docs/user/cli.md) · [开发与贡献](docs/development/README.md) · [架构](docs/architecture/README.md)

[MIT 许可证](LICENSE) · [版权声明](NOTICE.md) · [第三方许可](third_party/notices/THIRD-PARTY.txt)
