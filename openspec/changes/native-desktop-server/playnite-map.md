# Playnite 能力对照 · Lightstack 扩展设计依据

产品方 确认以 Playnite 的产品能力和开发者生态为目标。此表是设计覆盖范围，**所有 Lightstack 插件项均待实现和验收**。不加载 Playnite 的 .NET 程序集、PowerShell、XAML 或安装包。

## 参照版本与取舍

[官方扩展入门](https://api.playnite.link/docs/tutorials/extensions/intro.html)与 [Plugin 基类](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.Plugin.html)描述传统 SDK。下表 API 名称按这套可复核的文档列举。[Playnite 11 迁移指南](https://api.playnite.link/docs/wpfdevel11/manual/plugins.html)明确说明接口仍可能调整，已将不同插件类型合并、以异步回调代替旧事件机制，并介绍自定义字段、筛选、菜单及后台任务。这里将 11 版方向单列，不假定其接口与传统 SDK 同时存在。

Lightstack 以扩展 ID 为单位发布，以具体能力分别授权。一个包可以贡献主题、页面和逻辑。来源解析另走 Lua 契约，不因同一作者或同一安装目录获得界面或资料库权限。下表“共同”指桌面本机、桌面远程与浏览器使用相同定义。“库端”指持有资料库的 Go 进程，本机模式在电脑，远程两种模式都在 NAS。“限定”表示可满足一部分用户目标，表中明确缺口。

## 界面和交互

| Playnite 官方能力与 API | Lightstack 对应能力 | 适用范围与边界 |
| --- | --- | --- |
| [主题、视图及控件模板](https://api.playnite.link/docs/tutorials/themes/introduction.html)，Desktop 与 Fullscreen 分离 | 主题包声明颜色、字阶、图标、间距、密度、视图模板和布局变体，提供预览、恢复默认与高对比回退 | 共同。按窗口、输入方式与全屏状态选择变体。限定为宿主布局组件，不支持任意 WPF 样式树 |
| [主题与插件联动](https://api.playnite.link/docs/tutorials/themes/extensionIntegration.html)，PluginStatus、设置绑定与转换器 | 以已批准能力、公开显示字段和格式化器绑定。缺包、字段或版本时恢复默认控件 | 共同。转换器仅做有界显示计算，不执行任意表达式，不暴露私密设置 |
| [主菜单与条目菜单](https://api.playnite.link/docs/tutorials/extensions/menus.html)，GetMainMenuItems、GetGameMenuItems | 全局、作品、选择集、收藏关系菜单，支持分组、图标、排序、条件可见和多选上限 | 共同。窄屏进入上下文菜单。多选须逐项授权，不能把选中作品当作某条收藏关系 |
| [侧栏](https://api.playnite.link/docs/tutorials/extensions/ui.html)，GetSidebarItems、[SidebarItem](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.SidebarItem.html) | 导航按钮、独立页面、任务进度，进入和离开页面时激活或释放订阅 | 共同。窄屏移入导航抽屉，主机负责路由、滚动锚点与焦点恢复 |
| [顶部操作](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.TopPanelItem.html)，GetTopPanelItems | 顶部命令、可见性、状态提示和溢出排序 | 共同。无桌面的服务只提供状态，绝不创建窗口 |
| [视图控件](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.Plugin.html)，GetGameViewControl、AddCustomElementSupport、AddSettingsSupport、AddConvertersSupport | 详情区、阅读工具栏、播放器旁栏、卡片附加字段，组合列表、表单、进度等宿主组件 | 共同，限定。统一语义、焦点和映射，插件不能注入原生控件、直接绘制画布或读取视频帧 |
| [主视图](https://api.playnite.link/docs/api/Playnite.SDK.IMainViewAPI.html)，SelectedGames、FilteredGames、ApplyFilterPreset、OpenSearch | 按权限读取当前选择摘要、使用已命名的筛选预设、导航到搜索或详情 | 共同。只返回当前授权页，不向插件倾倒整库 |
| [全局命令](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.Plugin.html)，Searches、GetSearchGlobalCommands、[SearchSupport](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.SearchSupport.html) | 命令面板、关键字入口、受控本地查询及结果动作 | 共同。命令检索和联网查找分权，插件不能旁听其他搜索词 |
| [设置](https://api.playnite.link/docs/api/Playnite.SDK.ISettings.html)，GetSettings、GetSettingsView、VerifySettings、LoadPluginSettings、SavePluginSettings | 设置声明生成表单，类型检查、预览、取消、保存、迁移、恢复默认 | 共同。实例、账号、当前设备分开存储。浏览器调密度不会改变桌面 |
| [Dialogs、Notifications、Resources](https://api.playnite.link/docs/api/Playnite.SDK.IPlayniteAPI.html) | 宿主确认、表单、进度、错误和本地化资源，插件标明来源 | 共同。原生系统通知须设备允许，Web 以站内提示保底。权限和登录提示不允许替换 |

## 逻辑、数据与生态

| Playnite 官方能力与 API | Lightstack 对应能力 | 适用范围与边界 |
| --- | --- | --- |
| [GenericPlugin](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.GenericPlugin.html) 与脚本类扩展 | 声明动作和可选的受限 WASM 函数，支持自定义计算、数据转换和动作建议 | 库端执行。只返回有类型的数据，业务行为由 Go 判定。不执行宿主脚本 |
| [生命周期及选中事件](https://api.playnite.link/docs/tutorials/extensions/events.html)，OnApplicationStarted、OnApplicationStopped、OnGameSelected、OnLibraryUpdated | 界面挂载、选择变化、应用退出、扫描完成、收藏关系变更、任务状态通知 | 选择和焦点留在 UI。库变更在提交后投递，退出通知不能成为持久化的唯一机会 |
| [播放事件](https://api.playnite.link/docs/tutorials/extensions/events.html)，OnGameStarting、OnGameStarted、OnGameStopped、[CancelStartup](https://api.playnite.link/docs/api/Playnite.SDK.Events.OnGameStartingEventArgs.html) | 开始前提示或建议、已开始、停止、完成及取消。阅读也有对应事件 | 限定。原插件可阻止游戏启动，Lightstack 普通扩展无权阻塞内置播放、退出或授权。可取消自己发起的动作 |
| [游戏操作](https://api.playnite.link/docs/tutorials/extensions/gameActions.html)，GetPlayActions、GetInstallActions、GetUninstallActions | 打开指定版本、继续观看或阅读、选择轨道、导入预览、创建下载任务、移除指定虚拟入口 | 共同，按授权命令替代游戏控制器。卸载游戏没有删除媒体的对应动作，取消任务也不删除已发布文件 |
| [LibraryPlugin](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.LibraryPlugin.html)，GetGames、ImportGames、GetMetadataDownloader | 库端将授权目录或清单转成候选，预览差异、稳定 ID 去重、确认导入、增量刷新 | 库端。禁止直读任意路径或启动外部商店客户端。外部来源仍由 Go 和独立 Lua 来源处理 |
| [MetadataPlugin](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.MetadataPlugin.html)，SupportedFields、GetMetadataProvider 与[按需字段](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.OnDemandMetadataProvider.html) | 声明标题、作者、简介、标签、封面等支持字段，按需返回候选、出处与匹配依据，人工锁定优先 | 库端。Go 核验类型、版本和覆盖策略，网络请求由授权服务控制。游戏安装大小等字段不照搬 |
| [资料库操作](https://api.playnite.link/docs/tutorials/extensions/library.html)，查询、增改、引用关系、批量更新与数据变化事件 | 分页查询、受控资料补丁、收藏关系命令、差异预览、事务及提交后通知 | 库端。SQLite、PostgreSQL、MariaDB 共用 DTO 和用例。排除任意 SQL、直接写表、通用删除及物理路径访问 |
| [11 版迁移方向](https://api.playnite.link/docs/wpfdevel11/manual/plugins.html)，自定义字段、过滤、排序、分组和编辑分区 | 命名空间字段、可索引类型、受控筛选排序、详情表单区和显示组件 | 共同。全库排序须由库端在分页前完成，禁止拿当前页排序冒充全库结果 |
| [11 版后台任务和可配置菜单](https://api.playnite.link/docs/wpfdevel11/manual/plugins.html) | 可取消的索引或元数据任务，状态、进度与重试。用户可隐藏或调整入口顺序 | 任务在库端，控件在客户端。关闭远端窗口不取消已接受的任务，设备排序不影响其他设备 |
| [插件与主题分发](https://api.playnite.link/docs/tutorials/extensions/intro.html)、[主题版本兼容](https://api.playnite.link/docs/tutorials/themes/distributionAndUpdates.html)、[IAddons](https://api.playnite.link/docs/api/Playnite.SDK.IAddons.html) | 本地导入或受信目录、包检查、权限变更预览、启停、版本协商、更新、回退、恢复启动和卸载 | 本机用户管理本机包，管理员提供 NAS 包，账号自主启用。按版本隔离程序与用户数据。公共投稿目录另行决策 |
| [控制器事件与全屏状态](https://api.playnite.link/docs/api/Playnite.SDK.Plugins.GenericPlugin.html)、[宿主能力](https://api.playnite.link/docs/api/Playnite.SDK.IPlayniteAPI.html) | 由原生端映射媒体键、手柄、系统菜单、托盘、文件选择和受控深链 | 平台专属。Web 提供按钮、触摸、键盘和页面路由。无权限、无硬件或无图形服务时不承诺系统交互 |
| [Emulation、Paths、WebViews、ExpandGameVariables](https://api.playnite.link/docs/api/Playnite.SDK.IPlayniteAPI.html)、[文件 API](https://api.playnite.link/docs/api/Playnite.SDK.IGameDatabaseAPI.html) | 不适用或刻意排除。媒体播放器、授权上传、资源 ID 和登录流程分别由宿主处理 | 不做模拟器和 ROM 管理、启动器进程跟踪、命令行插值、任意嵌入浏览器、目录路径泄露或远程调用本地 OS |

## 对齐的验证方式

以作者能否独立发布一个功能、用户能否在相同资料库安全使用它为标准。每项贡献点都要有类型定义、权限说明、最小示例、失败场景、兼容范围和缺能力时的降级行为。对于自绘控件、启动否决、任意脚本和平台专属集成，保留差异说明，不计作等价实现。下一步见[统一契约和收藏夹示例](extensions.md)。
