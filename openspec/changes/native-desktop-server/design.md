# 架构决策 · MyGo 统一界面与独立无头服务器

## Context

**产品决定已更新。** 原生桌面是主体验，可独立使用本机库，也可登录远程服务器。浏览器按需访问同一台服务器，长期只维护一份 MyGo 视图源码。React 保留至替代版本验收和回退演练完成。历史实测的数值与限制仍有效，报告末次技术建议由本决策取代。

证据以 LightStack `legacy` 与 MyGo `v1.0.0-beta.15` 为准。下文区分本地验证、上游说明和待测目标。参见 [PRD](../../../docs/PRD.md)、最近一次存储验收、[产品决策](proposal.md)。

### 当前实现与可复核基线

| 位置 | 当前事实 | 对设计的约束 |
| --- | --- | --- |
| main.go、preview.go、Makefile | 根包是 `package main`，一处处理 flags、worker 查找、锁、扫描、HTTP 和内嵌 dist。默认回环 8174，另有家庭预览开关、固定代理主机与 `/lightstack/` 路径 | Web 已能独立交付。先分离启动和策略，再把业务移到可导入的包。正式远程 CLI 仍是 PRD 规划 |
| web、package.json | React 19.2.4、Tailwind 3.4.17、esbuild，JSX 加类型检查。请求用相对路径，写请求有 X-Center，上传走 XHR。状态轮询约 850 ms，按 revision 刷新整库 | 保留 DOM 阅读和播放器。大库须同时测快照传输、解析与布局，虚拟列表只能减少最后一项 |
| storage.go、locations.go、site_store.go | record.json 临时写、同步、替换和目录锁，另存站点授权。校验 Root、卷身份、受限目录和版本 | 新增三库契约，见[存储决策](storage.md)。路径重映射可能改变书签与作品身份，禁止自动改绑 |
| catalog、worker.c、metadata | 嵌入 24 个 Lua 文件，多个源共用脚本，Go 持有注册、请求和元数据匹配。C 子进程链接 Lua 5.4，仅加载 string，Linux 限 CPU 1 s、地址空间 64 MiB，Go 父进程 2 s 超时 | 文件数不代表可发布插件数。现有元数据是 Go 实现，Lua 限于来源解析。脚本隔离和 UI 扩展分开 |
| 播放器、timeline、upload_video.go | video 走 `/api/play/{id}` 和 ServeContent。按媒体时钟叠加已核验的本地弹幕，位置串行保存。上传可转 MP4。未发现完整 HLS 或外挂字幕播放链路 | 先保住现有 MP4、Range、续播与弹幕。字幕和 HLS 单列实验，不承诺现状支持 |

原服务编译检查使用 Go 1.25.5，仓库 go.mod 声明 1.25。用本地缓存、关闭模块联网与工具链自动下载，分别设置 GOOS，执行 `CGO_ENABLED=0 GOARCH=amd64 go build -buildvcs=false -o NUL .`（Windows 空设备）。Linux 主程序编译通过，Windows 在 inspect.go 和 timeline.go 的 syscall.Stat_t 失败，Darwin 在 timeline.go 的 Ctim 失败。该轮只验证编译，未包含独立 C worker。后续无头实验另行启动已有的 Linux 构建。不能从这里推断完整服务已可跨平台分发。

现有 dist 四个文件相加 334,735 字节，各自 gzip 9 后合计 99,574 字节，含 HTML、JS、CSS、主题启动脚本，不含封面、API 或浏览器。可用 Node 的 fs.readFileSync 和 zlib.gzipSync 逐项复核。这是原有产物参照。小样使用独立 Go 1.27.5 和 Go 模块。未连接 NAS。

## Goals / Non-Goals

- 每个系统与架构下载一个包，两入口可独立启动和退出。以进程树内存、可操作首屏、输入延迟、解码和可达性作为选型标准。
- 一套 Go 用例、数据模型、权限判定、插件定义和测试向量。三种使用方式按相同主体和测试向量产生相同业务结果。Windows 原生截图在跳转恢复后可见视频内时间 12.933 秒、界面 12.97 秒与弹幕 12。这是单点检查，不能代替长播放同步测试。允许平台特有的文件对话框、快捷键和系统媒体键。
- 仅设计与独立试验。小样不要求完成全部页面。首发不接任意网页、不共享磁盘状态、不分发任意来源包，移动端为后续选项。

## Decisions

### 1. 一套视图，三种使用方式

```text
共享 MyGo 页面、导航、交互状态、动作与语义模型
 ├─ desktop 本机 → 进程内适配器 → 本机 Go 用例 → 本机库与授权目录
 ├─ desktop 远程 → 原生 HTTP 客户端 ─┐
 └─ 浏览器 WASM → 同源 HTTP 适配器 ──┴→ 无头 server → 账号与权限 → Go 用例 → 服务器库与媒体
```

桌面优先，远程库与本机库由用户明确选择。远程桌面和浏览器可在同一账号下接续阅读和播放。远端的业务用例只在 server 运行。详见[连接、数据归属、权限及故障处理](remote-client.md)。本地 profile 不承接远端写入。未来 CLI 复用受限 HTTP 合约。

建议保留根目录 server 构建命令，逐步抽出 `internal/app`、`internal/platform`、`internal/httpapi` 和无平台依赖的 DTO。让 server 入口单独持有嵌入网页和 HTTP 生命周期。新建独立的 `client` Go 模块，包含共享页面、平台适配器和 desktop、js/wasm 构建入口。共享视图只依赖类型化的查询、命令、媒体、输入和语义接口，无数据库和宿主绑定。平台文件处理系统能力，禁止在组件里分别维护两套页面流程。模块置于同一父命名空间，独立 CI 从干净检出验证，不依赖开发者本机 replace 路径。

MyGo 固定版本的 [go.mod](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/go.mod) 要求 Go 1.27.3，还会引入不同版本的 x/image 等依赖。隔离客户端依赖，server CI 用 GOWORK=off 验证。两套工具链和模块解析必须跑同一批媒体识别、锚点和封面测试。跨端 DTO、动作枚举、错误码和主题使用共享 Go 定义，旧接口只维持过渡兼容。WASM 入口只能导入 UI、公开 DTO 和浏览器 HTTP 客户端，CI 对传递依赖和嵌入资源做允许清单检查，禁止业务存储、worker、凭据、系统目录、CGO 和原生绑定进入网页包。浏览器内文件上传使用用户显式选择的 File 对象。

| 方案 | 能复用什么 | 关键代价与取舍 |
| --- | --- | --- |
| **MyGo 原生 + React 网页** | 现有 DOM、服务和媒体 API，新增原生界面 | Windows 可不加载 WebView。需两套页面、焦点和自动化。仅用于过渡和回归，长期双轨已排除 |
| **同一 MyGo UI + WASM** | 视图、布局、样式、信号、组件测试 | 已选。将原页面一次迁至 Go，文件选择、视频、辅助语义和历史由平台适配。达标后退出旧 React |
| **现有 server + Wails v3 桌面** | React 页面复用最高，Go 与原有 HTTP handler 可通过 AssetOptions 适配 | WebView2、WKWebView、WebKitGTK 仍在桌面进程树。保留为对照。原生 UI 未达标时先保留现有产品，另行决定是否接受 WebView |
| **Wails v3 server build + desktop** | 绑定与运行时事件可共享。server build 可以无 CGO、无 GUI | 新增 HTTP runtime 与 WebSocket 事件面，需再做鉴权、代理挂载、不同用户的事件隔离及 CLI 兼容。已有 HTTP 服务没有迁移必要 |
| **Tauri 2 + Go sidecar** | React 和 Go API | 同样依赖系统 WebView，加 Rust 构建、每架构子程序、启动握手和回收，只有团队需要 Rust 能力时才重评 |
| **Electron + Go** | DOM、统一 Chromium 和开发工具 | 捆绑 Chromium、Node 及其更新责任。需要禁用 Node 集成、隔离上下文、校验 IPC 来源。对低常驻目标优先级最低 |

Wails [v3.1.0 发布记录](https://github.com/wailsapp/wails/releases/tag/v3.1.0)、[架构](https://wails.io/concepts/architecture/)、[静态资源适配](https://v3.wails.io/contributing/asset-server/)、[Server Build](https://wails.io/guides/server-build/) 支持上述区分。若做对照，桌面只注册选目录等窄服务，本地请求由同一授权 handler 处理。不要把整个 app 导出成绑定。验证 WebView 对 Range、取消和大文件流式上传的真实行为，不能把 4 GiB 文件塞入 JSON RPC。备选的临时回环媒体端点须另过鉴权测试。server 标签不能消除本项目的 C worker 和 FFmpeg 依赖。

对照资料包括 [Tauri WebView](https://v2.tauri.app/reference/webview-versions/)、[sidecar 打包](https://v2.tauri.app/develop/sidecar/)、[Electron 进程模型](https://www.electronjs.org/docs/latest/tutorial/process-model)及[安全清单](https://www.electronjs.org/docs/latest/tutorial/security)。这里只比较依赖和切换工作量，不凭框架宣传给内存排序。

### 1.1 一个发行包，按入口分离进程

建议命名为 lightstack-版本-系统-架构。每份包带独立的 server、desktop、共用版本说明、静态网页、按平台编译的必要工具及许可文件。网页可直接嵌入 server。用户可以双击 desktop 或直接运行 server。若增加统一入口，使用无 GUI 依赖的薄启动器，显式接受 desktop 或 serve，未知参数报错。Linux 用 exec 交接 PID 与信号，Windows 服务直接指向 server.exe，启动器不能驻留、创建浏览器或探测显示器。

| 发布目标 | 工具链、媒体和系统差异 | 发行与验证 |
| --- | --- | --- |
| Windows amd64、arm64 各一份 | Go 原生界面走 D3D11，Media Foundation，需核对媒体组件缺失、WARP 与高 DPI。C worker 需目标架构 C 编译器、Lua 5.4 和 Windows 进程隔离适配 | ZIP 含两个 exe，Windows SDK [SignTool](https://learn.microsoft.com/en-us/windows/win32/seccrypto/signtool) 签名和时间戳。仅 amd64 小样实播 |
| macOS amd64、arm64 各一份 | Metal、AVFoundation / AVPlayer，目录授权、文件标识和休眠恢复独立适配。平台工具用 Xcode / clang | ZIP 含 .app 和独立命令行服务。Developer ID、codesign、[公证与装订](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)。双架构合包可后评。仅交叉编译 |
| Linux amd64、arm64 各一份 | 原生窗口需 GTK 4.14+、字体、图形驱动和 GStreamer 1.x 及相应解码插件。窗口与系统播放库按发行版验。C 工具用目标 ABI 构建，区分 libc | tar 包按架构，附校验和与签名。server 的安装、启动和服务单元均不要求桌面库。x64 无头启动实测，arm64 仅编译 |

桌面和 WASM 网页由同一套 Go 视图配合平台文件构建。server **不导入**视图。六目标的小样都在 CGO_ENABLED=0 下编译，通过运行时动态解析系统接口的窗口仍依赖目标机图形与媒体设施。完整产品的 C worker、FFmpeg、FFprobe 另算。没有适配完文件与进程部分前，不发对应平台正式包。系统媒体设施由目标系统提供，一次下载不保证任意 Linux 桌面离线就具备全部解码器。

单一可执行文件虽能在 main 按参数分派，导入图与包初始化却发生得更早，动态装载、资源打包、平台签名与每次升级的验证范围都会扩大。自解压方案还引入可写可执行目录、检验与失败清理。优先单包双程序，避免 NAS 安装器拉入 GTK。GUI 仅占归档和磁盘空间，服务不能映射、执行或初始化它。若拆系统安装包，桌面库不能成为无头安装的强制依赖。

验证流程包括 go list -deps 对传递依赖设禁用清单、检查 ELF 的 NEEDED 与解释器、核对发行包依赖，在无 DISPLAY、Wayland 和图形运行库的最小 Linux 上从同目录只运行 server。抓取进程树、/proc/maps、线程、RSS、空载 CPU，再执行网页、API、流式下载与取消。GUI 映射或子进程即判失败。当前小样验证了依赖图、无头启动与部分资源指标，原始结果中记录了范围。完整发行包、空载长测与实际 NAS 硬件待验。

### 2. MyGo 能共享到哪一层

依据 [beta.15 发布记录](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.15)、[README](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/README.md)、[渲染](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/ui/rendering.md) 和 [浏览器](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/ui/browsers.md)。锁定这个标签做验证。该版仍为 beta，发布说明中有协议与辅助功能 API 破坏性变更。指定维护者跟踪发布、依赖和安全修复，升级要重跑样机，框架类型只留在视图适配层。

- 使用 `ui.View` 和原生窗口。控件由 MyGo 绘制，和直接使用 Win32/AppKit 系统控件有区别。Windows 走 D3D11，可回落 WARP，macOS 走 Metal，Linux 原生 UI 依赖 GTK 4.14+，Vulkan 不可用时可回落 CPU。纯 Go 构建不能消除驱动、字体、图形与解码运行时成本。
- 浏览器用独立构建入口，`mygo build -platform web` 或 `GOOS=js GOARCH=wasm` 编译，配套相同工具链的 wasm_exec.js 和 application/wasm。迁移期以独立可关闭路径提供，静态资源、历史路由和请求按挂载前缀解析。仅 HTTP 访问后端。Bind、宿主 IPC、文件对话框和托盘均不能充当浏览器能力。
- 浏览器以 WebGL 2 画 canvas，支持回落 2D，输入法由隐藏文本区承接。上游明确写明辅助技术目前看不到画布内容。没有可验证的语义树、焦点、键盘、正文选择和读屏等价性前，不能把它设为唯一 Web 入口。原生侧 [辅助功能指南](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/ui/accessibility.md) 与 [架构表](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/architecture.md) 对 Linux 的描述有差异，按实际 Orca 结果定级。
- 书架使用 [ui.List](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/ui/list.md) 按行虚拟化，网格按可见列分行，以作品 ID 保留选中和滚动锚点。分页请求按修订号作废，后台限量解码缩略图，页外取消，缓存按解码字节而非图片数量限制。漫画只预解相邻页。小说使用 Go 已生成的章节与锚点，字体放大或列数变化不重新定义阅读进度。测试中文换行、标点、选择、复制、查找和长段落。
- 绘制按需刷新。将 I/O、查询和图像解码移出窗口事件回调。WASM 下不能假设 goroutine 使主线程并行，测量长任务后再决定浏览器解码或 Worker。避免把浏览器拖入文件交给框架默认的内存保留机制，尤其要测试超大上传的取消与峰值。
- 桌面由用户主动选择文件夹，后端授予库范围内的句柄。可增加系统菜单、媒体键、全屏与恢复位置，默认关窗保存并停止任务，托盘驻留须明确开启。深链只接受限定动作和资源 ID。浏览器后退仍遵循 URL 历史。Android 与 iOS 只做能力盘点，另验系统文档授权、沙盒、后台、触屏、软键盘和签名，不据桌面结果宣布移动支持。

### 2.1 浏览器平台适配与替换条件

同一套 MyGo 页面生成布局、焦点顺序、语义角色、控件名称、状态和动作 ID。原生、Web 消费同一个状态树。Web 适配层可以使用最少的 JS 和 DOM，限于浏览器能力。禁止额外编写一套页面路由、业务表单、状态仓储或 React 功能实现。

| 特殊能力 | Web 平台适配 | 验收底线 |
| --- | --- | --- |
| 辅助技术和焦点 | 从语义模型同步真实可聚焦 DOM 控件，双向映射键盘、点击与焦点。屏幕阅读器只读一个控件，画布不重复朗读 | 读屏可独立登录、找到作品、播放、阅读、保存书签和返回。测试 NVDA、VoiceOver、键盘与 200% 缩放，焦点可见且不丢失 |
| 中文与正文 | 可选择的 DOM 正文和真实输入框，复用同一章节与锚点。输入法组合期间暂停提交 | 真实中文候选选择只提交一次。正文可选、可复制、可查找，换行和缩放后恢复到同一内容 |
| 移动布局 | 共享组件按可用宽度切换布局，适配安全区、软键盘、手势、浏览器历史和旋转 | 在 360 和 390 CSS 像素宽度触屏实测，无横向裁切，弹窗关闭和返回恢复列表锚点 |
| 播放 | 优先同源 HTML video，弹幕按媒体时钟叠加，WebGL 取帧保留为验证对照 | 用户手势播放、暂停、seek、倍速、字幕、前后台和全屏。系统全屏丢失叠层时提示降级，时间与进度正确 |
| 加载与网络 | 静态资源按版本压缩缓存，私有请求同源且可取消，加载器提供进度、错误和重试。大图限量解码，弱设备释放离屏资源 | 验证子路径、断线恢复、资源版本失配、WebGL2 不可用及上下文丢失。2D 或语义控件降级仍可完成核心流程，不允许黑屏、崩溃或无限重载 |

Web 用于临时访问。允许减少预取、降低动效或缩小缓存。替换前逐项对照当前资源库、原始目录、发现、下载、收藏、阅读、播放、进度、书签、上传、来源与目录设置。按同一角色检查成功、空白、错误和拒绝权限，不能以“临时使用”为由悄悄删除原有功能。若语义层必须复制页面逻辑才可用，暂停替换并提交具体差距给 产品方。

### 3. 播放与远端鉴权

依据 [ui.Video](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/docs/ui/video.md)、[打开媒体的 API](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/ui/video/video.go) 和 [时钟源码](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/ui/video.go)。这些是上游支持范围，仍需实机验证。

| 客户端 | 第一选择 | 需要验证的失败条件 |
| --- | --- | --- |
| Windows 原生 | Media Foundation 解码，D3D11 共享纹理，可能有 GPU 内拷贝 | 无硬解、WARP、缺解码器、拖动、休眠唤醒与缩放切屏 |
| macOS 原生 | AVPlayer / VideoToolbox 与 Metal | 目录授权在重启后是否有效，拖动后画面与时钟是否同步 |
| Linux 原生 | GStreamer 1.x 与 Vulkan，按设备和插件决定实际解码与传输 | 缺插件、无 DMA-BUF、CPU 回退、退出释放缓存。与无头包依赖分离 |
| MyGo WASM | 首选 DOM video 平台适配，已验证的 WebGL 取帧用于对照 | 上传纹理成本、跨域限制、自动静音、上下文丢失、全屏与字幕层 |
| 现有 Web | DOM video 作为基线，文字或透明画布只叠加弹幕 | 键盘、画中画、全屏层级、浏览器媒体策略和挂载路径 |

**桌面本地**。按 ID 在 Go 校验授权范围、卷、版本和当前文件。优先使用播放器能安全消费的本地资源。上游 Open 接收路径，不能假定接受已校验的文件句柄。路径复开存在替换风险，样机必须测打开前替换文件或符号链接。不能保证一致性时，评估系统媒体源适配器或仅供播放器的受限流。禁止将整部电影 OpenData 入内存。若必须引入回环，须单独评审，仅随机回环端口、每次播放短期授权、范围限单个资源、验证 Host、拒绝重定向与无授权访问，退出撤销，不开放文件管理或通用 API。播放器不能携带安全授权则该路线不通过。

**桌面远程**。按[媒体流契约](remote-client.md)逐平台验证每次 Range 和重连授权。远端仅提供受控资源标识，不传本机可执行路径。

**网页**。先保留浏览器同源 [HTTP Range](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests)。覆盖 HEAD、初始与尾段 206、Content-Range、非法范围 416、拖动取消、会话失效和子路径反代。实验 DOM 叠层时共享同一定位容器，视频之上放透明弹幕层和可聚焦控件，按 DPR、滚动、裁剪与全屏重算矩形。无法参与系统画中画的叠层须提供明确降级。HLS 用自有测试流，先测原生能力，再按 MSE 条件评估 [hls.js](https://github.com/video-dev/hls.js)，清单、分片和跳转均须受控。无支持时提示，不自动请求第三方服务。

**字幕与弹幕**。保留现有 SHA-256 匹配的 .danmaku.json 与服务端清洗规则。抽样保持现有 7 秒显示窗口、最多 4 条。MyGo Position 的响应式订阅以四分之一秒更新，不能直接拿来驱动逐帧位移。用渲染帧查询或对媒体时钟短距插值，暂停、缓冲、变速和 seek 后重建可见集合，不能用独立墙钟累加。Web 优先 [requestVideoFrameCallback](https://developer.mozilla.org/en-US/docs/Web/API/HTMLVideoElement/requestVideoFrameCallback)，回退 currentTime。先用 [WebVTT](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/track) 和本地时间文本验证；ASS 样式、字体和 libass 另行验证，简化显示不得标成完整 ASS。比较软解、首帧、拖动和音画偏移。点关闭须显式释放播放器并停止声音。

**WebView 对照**。若批准测试 Wails，使用同一份受控流和页面分别跑 Windows WebView2、Linux WebKitGTK、macOS WKWebView。记录 [WebView2 Runtime](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution) 版本与离线安装方式、WebKit/GStreamer 插件和系统版本。逐项实播 H.264/AAC、Range、HLS、字幕、弹幕、全屏和文件上传。嵌入方式、解码和网络协议不同，系统浏览器的成功不能替代 WebView 测试。

### 4. 实例与数据边界

数据库选用 database/sql 和三套方言适配，桌面默认 SQLite，服务可配置 SQLite、PostgreSQL 或 MariaDB。见[存储设计与契约测试](storage.md)。以下文件行为是迁移前的兼容要求。

- server 保持基于 os.Root 的目录约束、锁、原子提交和既有 ID。公开包不沿用家庭免登录或私有主机名，监听范围扩大需明确配置认证、代理与传输保护。核验 Host、Origin、代理信任和会话。X-Center 只是请求约定，不能替代身份。上传操作与扫描路径分别是从浏览器发送字节和让服务读取已有目录。
- desktop 两种模式都不启动本机 server。本机模式的应用数据分别落在当前用户的 LocalAppData、Application Support 或 XDG 数据目录下，含独立状态、授权、缓存和插件许可。媒体仅指向用户选定位置。禁止跟 server 共享可写 profile，同一实体目录经别名访问也要被锁识别。桌面应用只接收受控命令，不能从 URL、拖放文本或插件直接执行路径。远端连接使用受控媒体流和有权限的 DTO，禁止远端提供原生界面代码或授予本机目录访问。
- 平台层拆出文件 ID、卷、变更时间、大小写和 Unicode 规范、锁、原子替换、挂载枚举、子进程与媒体输入。Linux 原有 inode 版本算法保持不变。Windows 验证卷与 File ID、长路径、盘符和重解析点，macOS 验证时间属性、权限及移动盘。FFprobe、封面和上传目前依赖 /proc/self/fd 与 ExtraFiles，还需验证硬链接发布、目录同步和取消进程树。不支持的盘拒绝写入并解释，不能静默改写原盘。先验证平台可行性再开放写操作。

### 5. 插件能力与 Playnite 对齐

产品目标已定。以[Playnite 官方 SDK 能力矩阵](playnite-map.md)逐项核对主题布局、视图、菜单、设置、事件、逻辑、导入、资料、操作与分发。传统 SDK 与 Playnite 11 迁移方向分别标明。只对齐适用的能力，Windows 游戏平台特有机制、二进制和 XAML 不在兼容范围内。实现进度与能力目标分别记录。

**建议方案**见[统一扩展契约与收藏夹实例](extensions.md)。一次发布一份 manifest，声明贡献点、必需及可选能力、设置作用域、版本和授权。MyGo 渲染器负责布局、语义、焦点和交互，受限 WASM 在库端隔离执行逻辑，Go 对命令、数据、版本和权限拥有最终决定权。WASM 运行时仍待验证，未引入依赖。Lua 只用于来源插件。当前元数据匹配由 Go 实现，后续元数据扩展返回字段候选，不复用 Lua 作为 UI 或通用插件语言。

| 选择 | 理由及边界 |
| --- | --- |
| 声明式主题、页面、菜单、表单、查询与动作 | 同一包可用于本机、桌面远程和浏览器。缺少原语时升级宿主，无自定义任意代码执行 |
| 可选 WASM 逻辑模块 | 承担声明无法表示的转换、候选、事件处理和动作建议。远程逻辑只在 NAS 运行，Web 本身的 MyGo WASM 与第三方模块隔离 |
| 不采用网页扩展或动态库作为通用技术 | iframe 需要另一套原生承载环境。[Go 动态 plugin](https://pkg.go.dev/plugin) 缺少 Windows 和浏览器支持，进程内执行也无法满足第三方权限边界 |

NAS 管理员提供和审核包，账号选择启用，设备单独保存密度、视图排列及快捷键。本机库单独管理本机包。只移除一条收藏关系的动作以宿主当前选择和确认记录为准，不能删除其他入口或媒体。服务端只提供已授权声明和受控数据，不能向桌面安装插件。来源扩展独立授权。现有 argv 传数据方式在开放第三方来源前改为有界管道，对进程树、网络、文件和资源分别限权。

<a id="ui-plugin-choices"></a>

#### 仍需 产品方 决策

建议首版从声明和宿主组件起步，同时约定逻辑模块接口。本阶段实现隔离逻辑，面向第三方开放前另验安全边界。暂不提供任意自绘，先支持离线导入及自托管目录。是否将逻辑、自绘或公开投稿目录提前到首发，分别影响安全测试、跨端语义和持续审核成本。详见[验收与待定事项](extensions.md)。

## Risks / Trade-offs

### 最小验证方案与停止条件

小样已完成播放器切片。以下是下一轮产品验收，仍需在相同数据、相同分辨率、发布构建下比较 A 现有 DOM、B MyGo 原生、C 与 B 共享视图的 MyGo WASM。若批准额外对照 D，再用 Wails 加载 A，保持后端和任务相同。A 与 C 用同一个无头服务和相同 HTTP 数据，B 分本机进程内与原生远程 HTTP 两轮，远程轮与 C 复用同一服务和权限向量。先只读，再在隔离临时 profile 中验证写入和重开。不得使用真实用户库或依赖在线站点。

1. 以固定种子生成一万条作品摘要、混合中英文长标题、缺图和错误项，用自有缩略图。虚拟列表快速滚动、切换视图、调整窗口、中文拼音合成再选词，进入详情后返回原位置。把加载全量数据和加载已分页数据分开报告。
2. 打开一组大图、100 页漫画、长篇 UTF-8 和 EPUB。缩放、翻页、复制、选择文本、写中文命名书签并重启恢复。手机宽 390、桌面 1440、缩放 100% 和 150%，键盘全流程、亮暗主题、降低动效、读屏人工复查。至少验证 NVDA 与一个浏览器，后续平台补 VoiceOver、Orca 和实机输入法。
3. 播放自有 1080p H.264/AAC，20 分钟内拖动 10 次、切倍速、全屏、最小化、切前后台、模拟丢失 GPU 和解码失败。使用时间标记核对三处字幕与弹幕。复用同一视频另测 HLS，另外记录 ASS 的样式符合度。以收藏整理示例验证扩展主题、页面、单条关系命令、设备偏好和撤权。
4. 至少一台固定 Windows x64 集显机器，另记可用低配机器。固定供电模式、DPI、驱动、编解码包、语言和样本哈希。冷启动用冷文件缓存或重启后独立测，暖启动与首次建库分开。每种启动至少 20 次，报告原始值、p50、p95 和异常原因。计时从进程创建或网页导航至首屏可搜索且首批作品可点击，不能以窗口出现替代。空闲稳定 60 秒后读数，连续 30 次打开关闭详情和视频，保存帧时间与内存曲线。
5. 记录全进程树私有字节、私有工作集、共享页、GPU 专用与共享显存、空闲 CPU、解码方式、磁盘安装大小。Windows 使用 WPR/WPA 与进程计数器，Linux 另报 PSS，macOS 另报 physical footprint，禁止混为同一指标。浏览器记录空白 profile 与单标签增量，WebView 含渲染器和 GPU 子进程。WASM 另报原始、gzip、Brotli、加载器、字体、实例化耗时、线性内存峰值和 JS 堆。分别跑冷缓存 20 Mbps / 50 ms RTT、局域网和热缓存。服务进程单列。MyGo 的 MYGO_FRAME_STATS 仅作诊断，不把开启探针的数字当发布样本。

| 指标 | 建议的产品门槛，短测仅提供风险信号 | 失败处理 |
| --- | --- | --- |
| 原生启动与内存 | 已建库冷启 p95 ≤ 2 s，暖启 ≤ 1 s。空闲进程树私有工作集 ≤ 120 MiB，CPU 平均 ≤ 1%（整机），循环后稳定增量 ≤ 15 MiB | 先定位驱动、纹理、worker 与整库快照。若有 D，B 较 D 空闲私有工作集希望降低至少 25%，未测 D 就不声称省了多少 |
| 交互 | 60 Hz 滚动帧间隔 p95 ≤ 20 ms，点击到可见反馈 p95 ≤ 100 ms，输入法不丢字或重复提交 | 分离布局、解码、RPC 与分页瓶颈，不能靠裁掉封面或减少样本过关 |
| Web 独立观测 | 记录包体、冷暖首屏、峰值与稳态内存、重开释放、掉帧和移动网络表现。原 2 MiB 增量与 React 1.25 倍内存仅为历史参照 | 单项比原生或 React 更重不阻止替换。黑屏、失去响应、内存耗尽、缺少可访问语义或核心流程失败会阻止替换 |
| 媒体 | 继承原 PRD 的局域网首帧 ≤ 3 s、20 分钟无缓冲停顿、三处同步误差 ≤ 0.5 s。加测 seek 后画面恢复 p95 ≤ 1 s，记录掉帧率 | MP4、续播或安全打开失败阻止桌面晋级。HLS、ASS 独立标注已测平台与不支持项 |
| 可用性与安全 | 中文输入、阅读选择、键盘与读屏、拒绝越权、本机离线可用、远程未同步提示和已确认进度可恢复必须全过 | 禁止用更快的跑分抵消失败。画布不具备可读语义时保留 DOM |

**切换规则**。桌面本机、桌面远程与 Web 分开验收。Native 的内存、响应和播放要求保持独立。新 Web 须通过上面的功能矩阵、辅助技术和跨端冲突回归，验证旧版兼容与回滚后才切换默认入口。验收前线上继续用 React。切换后保留上一可用发行包和兼容 API 供限期回滚，观察期结束后退出旧页面构建与双份测试。若仍有障碍，列出阻断项并修复平台适配，双 UI 长期维护须另作产品决定。

### 维护与开源

MyGo 本体为 [MIT](https://github.com/egoist/mygo/blob/v1.0.0-beta.15/LICENSE)，不代表其依赖、驱动、编解码器或作品可以一起分发。按实际构建标记与打包清单生成 SBOM，核对 Go、npm、Lua、字体、图标、样片与 [FFmpeg 构建选项](https://www.ffmpeg.org/legal.html)。检查 LGPL、GPL、nonfree、源码提供、署名与对应分发方式。根目录没有明确项目许可，需权利人选择。

依据 插件来源记录，先把未逐项完成来源、许可、访问条件与内容政策审查的脚本、注册表、测试回放及其 Go 特定逻辑排除在公开构建之外。仅在设置里关闭仍可能被 embed 打包。发行前用独立干净导出验证源码和二进制，扫描全部可达历史、LFS、分支、标签、CI 日志、安装包、截图、个人路径、主机名及令牌，发现泄露先撤销轮换。独立复核 NOTICE、许可、默认权限、依赖锁定和打包可复现性。任何未决项阻止发布。此处不修改历史或公开远端。

## Migration Plan

1. **先锁定现状。** 以失败的接口契约和平台构建测试开始，冻结已有 HTTP、Range、文件身份、授权和状态快照。在迁移窗口保留可构建的原入口。
2. **扩展独立验证。** 独立模块、隔离测试库，只实现以上切片和必要平台探针。优先验证受保护视频流、账号切换和 Web 语义层。对照 B/C 与 A，记录每项替换条件。此时不迁移生产状态。
3. **通过评审再拆核心。** 先用文件适配器固定契约，再按存储设计实施三库和离线转换。按查询、阅读与进度、播放、受控写入的顺序逐个移出 main。每一步先补失败测试，保留旧 HTTP 适配和序列化，只有存储格式与接口兼容时才直接切回旧入口，否则按存储回退方案恢复。不要一次重写 Linux worker、全部来源和 UI。
4. **接入远程与切换网页。** 先让两类远端客户端共用身份、能力、库和进度契约，再逐页迁移。交叉验证本机离线、双端接管、撤权和多版本兼容。通过功能与可用性矩阵后执行限期切换。
5. **逐平台交付。** Linux amd64 和 arm64 在无 GTK、WebKit、DISPLAY 环境构建及启动。分别检查主程序依赖图与 worker 动态链接，测试 Web 根路径和子路径。Windows 先做离线安装、更新、卸载保留数据、无管理员权限和签名校验。macOS 后验签名、公证和沙盒，Linux 桌面按发行版声明 GTK 和 GStreamer 依赖。各包在干净机器核对缺依赖提示和残留进程。
6. **分阶段验收插件。** 先验证三模式声明贡献和撤权，再验证逻辑隔离与分发。来源独立评审。退出问题版本时禁用扩展、切回原入口，必要时只恢复对应 profile 的快照，媒体文件不迁移。迁移窗口提供回到上一版的操作，回退不能丢失已确认的远端记录。发布审批独立进行。
