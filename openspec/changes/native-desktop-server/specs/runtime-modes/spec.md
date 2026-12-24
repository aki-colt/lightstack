## Purpose

让个人电脑在没有网络服务时也能管理本地作品，同时让无显示设备的服务器通过浏览器提供同一套媒体管理功能，并保持数据和权限边界清晰。

## ADDED Requirements

### Requirement: 两个入口独立启动
The server SHALL operate without graphical runtime packages or a display. The desktop in local mode SHALL operate offline with its own native window and no externally accessible listener.

#### Scenario: 无头启动
- **WHEN** 管理员在没有图形环境、桌面总线或 WebView 的 Linux 上启动服务器
- **THEN** 服务不弹窗或打开浏览器，默认仅在回环地址提供需认证的 API 和网页，非授权请求不能读取目录、作品和媒体字节

#### Scenario: 本地离线
- **WHEN** 用户断网并关闭服务器后首次打开已安装的桌面包
- **THEN** 可选择本机媒体目录、浏览、阅读、播放和记录进度，不要求登录、下载运行时或启动浏览器，退出后不遗留服务进程

### Requirement: 每份库独立授权与持久化
The system SHALL distinguish device-local and server libraries and reject independent storage owners opening the same writable profile while permitting multiple authorized clients of one server.

#### Scenario: 两端存在同名文件
- **WHEN** 浏览器选中服务器目录而桌面本机模式选中本机目录
- **THEN** 只操作各自授权范围内的文件，进度、收藏、插件、站点会话和缓存互不覆盖，网页不能调用宿主系统对话框

#### Scenario: 复用状态或磁盘被替换
- **WHEN** 第二入口指向已加锁的同一状态，或者已授权路径对应另一块磁盘
- **THEN** 拒绝冲突写入，提示恢复原盘或明确重新选择，已有数据保持原样

### Requirement: 相同行为和可达性
Both clients SHALL enforce identical library rules and preserve keyboard, input method, accessibility and resume behavior.

#### Scenario: 阅读、播放与版本变化
- **WHEN** 在同一许可样本中翻页、拖动、保存命名书签、退出重开，随后替换原文件
- **THEN** 同账号同服务端库的客户端恢复已同步进度，本机库独立恢复自己的锚点和时间，校验失败时不跳到新文件，字幕或弹幕失败不阻塞正片

#### Scenario: 网页兼容
- **WHEN** 用户使用直连或子路径入口、窄屏、中文输入法、键盘和读屏器，或浏览器禁用图形加速
- **THEN** 可以搜索、选择结果、阅读、保存书签和返回列表，无需原生桥，辅助技术可读名称、状态与正文

### Requirement: 分发隔离
The public distribution SHALL exclude private state, credentials, unapproved providers and unlicensed assets.

#### Scenario: 使用干净发行包
- **WHEN** 新用户在空配置环境首次启动任一入口
- **THEN** 不包含维护者的环境配置和测试资料，不自动访问外部站点，不加载未审批扩展

### Requirement: 同一发行包支持两种运行模式
Each supported OS and architecture SHALL have a single download with independently invocable desktop and server modes.

#### Scenario: 无桌面环境使用完整发行包
- **WHEN** 用户在没有显示服务、GTK、GStreamer 和 WebView 的 Linux 机器解压完整包并只启动 server
- **THEN** 网页、身份校验、API 与视频 Range 可以使用，依赖图和进程映射无 GUI，未启动 desktop 或浏览器，退出不留 GUI 子进程

#### Scenario: 仅打开桌面
- **WHEN** 用户从同一系统架构的发行包只启动 desktop
- **THEN** 无需先运行 server，可管理授权的本地目录，关闭窗口后按用户设置退出

### Requirement: 一套 MyGo 页面与平台适配
Native desktop and browser builds SHALL share MyGo page definitions, navigation, actions and semantic state. Platform adapters SHALL handle platform-specific presentation and transport.

#### Scenario: 验证页面复用
- **WHEN** 在同一阅读页添加书签动作并构建原生与 WASM
- **THEN** 只有一份页面和动作定义，原生及浏览器均可通过键盘操作，浏览器还能在窄屏触控操作、使用输入法、选择和复制正文并由读屏器获知进度

#### Scenario: 验收后替换旧网页
- **WHEN** 共享页面覆盖原生产功能，媒体、授权、辅助技术、移动布局、兼容及回退演练均通过
- **THEN** Web 入口可切至 MyGo WASM，观察期结束后退出 React 构建，不以 Web 与原生性能相同为前提

#### Scenario: 网页功能退化
- **WHEN** 新网页缺少读屏语义、发生持续卡死、无法播放或丢失原有核心操作
- **THEN** 保留现有生产入口并修复平台适配，禁止以包体或启动跑分替代验收
