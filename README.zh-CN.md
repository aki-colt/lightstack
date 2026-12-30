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

用 LightStack 管理散落在不同目录里的视频、音乐、照片、漫画和电子书。保留原来的文件夹结构，像《Currents》这样的海洋短片，既可以收进「水下世界」，也可以加入「周末片单」，硬盘里只存一份。

LightStack 用 **Go 和 MyGo** 构建轻量的原生桌面应用，界面直接绘制，无需 WebView。从浏览封面到打开影片、翻阅漫画，操作都在同一个窗口里，响应轻快。

<img src="./docs/assets/screenshots/collections-zh.webp" alt="Windows 浅色模式下的收藏夹。六个收藏夹共用同一批影片、漫画和书籍。" />

## 核心特色

- **跨目录找作品**　看封面挑选，按标题或作者搜索，也可以组合多个标签筛选。作品资料只需改一次，各个收藏夹里都会更新。
- **一个系列，多种归类方式**　同一个系列收藏夹可以同时放在「科幻」和「导演作品」下。一部作品即使出现在多个子夹里，上级收藏夹也只计一次。
- **换台设备接着看**　用同一账号连接家里的媒体库，就能继续上次的播放或阅读。想重温某个镜头或书页，还可以加个书签，写上名字和备注。
- **给媒体库换个样子**　在「设置 → 主题扩展」里浏览 [LightStack Addons](https://github.com/aki-colt/lightstack-addons)，预览并安装主题，也可以[从 ZIP 安装](docs/operations/addons.zh-CN.md)。播放或阅读时点击左上角标志就能切换。
- **发现**　可以同时搜索多个来源，这项功能仍在完善中。

## 界面一览

在「资源库」里点开作品，就能原地查看所在目录、作者、标签和简介，收起后接着浏览。

<img src="./docs/assets/screenshots/details-zh.webp" alt="资源库里展开的《A Summer Frequency》，显示作者、标签、简介和编辑资料入口。" />

<p>
  <img src="./docs/assets/screenshots/player-zh.webp" width="49%" alt="深色模式下播放《Currents》，画面下方显示进度条、字幕控制和进度同步状态。" />
  <img src="./docs/assets/screenshots/reader-zh.webp" width="49%" alt="漫画《A Summer Frequency》的第一页，可以翻页和添加书签。" />
</p>

*深色模式下的视频播放器和漫画阅读器。[查看 Windows 客户端大图](https://github.com/aki-colt/lightstack/tree/main/docs/assets/screenshots)*

## 在自己的电脑上用

**Client** 提供 Windows、macOS 和 Linux 原生桌面应用。[打开本机媒体目录](docs/operations/server.zh-CN.md#本机使用)就能离线使用，无需注册账号或启动服务。

用它听音乐、看电影，播放时可以切换 ASS 或 WebVTT 外挂字幕。想看书时，也能直接翻阅 CBZ 漫画、TXT 和文字版 EPUB。

## 和家人一起用

在 NAS 或家里的电脑上运行 **Server**，选好要自动扫描的目录。以后放进去的媒体会自动入库。家人可以用桌面客户端连接，也可以直接用浏览器打开。

加入家庭后，大家可以一起整理收藏夹、打开彼此的书签，各自的观看和阅读进度互不影响。

[配置家庭服务器并连接设备](docs/operations/server.zh-CN.md)

## 用命令行和 AI Agent 整理

**Client** 自带 `lightstack` 命令行工具。脚本和 AI Agent 可以查询本机或家庭服务器上的作品、编辑资料、整理收藏夹。借助 JSON 输出和固定的退出码，还能把多步操作串起来，比如找出某位导演的电影，整理成一份片单。

想在本机库里搜索「Ocean」，先关闭桌面应用，再到 Client 解压目录下运行这条命令。媒体目录和数据库路径要和桌面端使用的一致。

```sh
./lightstack --json --media ./Media --state ./local.db library search Ocean
```

[CLI 命令与认证](docs/user/cli.md)

## 技术栈

- **Go 与 MyGo**　同一套界面代码在桌面端编译为原生应用，在浏览器里以 WebAssembly（WASM）运行。无头 Go 服务端提供网页客户端和 HTTP API。
- **数据库**　本机和服务端默认使用 SQLite，服务端还可选 PostgreSQL 或 MariaDB。
- **[扩展机制](internal/extensions/README.md)**　插件通过清单定义主题配色、收藏视图和菜单操作。内置来源适配器使用 Lua，实验性的插件逻辑由 wazero 在受限的 WebAssembly 环境中运行。

## 路线图

- **来源搜索**　提升跨来源搜索的稳定性，减少单个来源响应慢或不可用时对其他结果的影响，简化来源的接入和维护。
- **按来源自动匹配作品资料**　计划让 LightStack 从你指定的来源自动匹配作品。你可以核对并确认匹配结果，也可以手动改写单个字段。

[开发与贡献](docs/development/README.md) · [扩展开发指南](internal/extensions/README.md)

[MIT 许可证](LICENSE) · [版权声明](NOTICE.md) · [第三方许可](third_party/notices/THIRD-PARTY.txt)
