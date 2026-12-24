> 本目录是获批的迁移设计快照。历史验证资料与原生产实现独立保存。当前执行状态见 [实施任务](../portable-library/tasks.md)。

# Lightstack · 一套 MyGo 界面，桌面优先

## Why

用户希望在个人电脑离线管理作品，也能在同一客户端连接家庭 NAS。平时用原生桌面获得快速启动、低常驻和流畅播放，需要临时访问时从浏览器直接打开。产品长期只维护一套页面与交互源码。

## What Changes

**产品方 已决定**采用 MyGo 原生与 MyGo WASM 共用 Go UI。React 在切换前承担现有生产服务和回归对照。新网页达到功能和可用性底线后替换 React，结束双轨开发。接受 Web 更高的资源消耗，保留实测数据和无障碍要求。

| 入口与模式 | 用户操作 | 数据边界 |
| --- | --- | --- |
| desktop · 本机 | 断网启动，选择本机文件夹，播放、阅读、收藏 | 当前用户独立资料库，默认 SQLite。进程内调用 Go 用例 |
| desktop · 远程 | 添加服务器、登录账号、选库，在原生界面访问 NAS，可切回本机 | 统一 HTTP API，账号、授权、媒体、进度、收藏、来源和任务由服务器持有 |
| 浏览器 · 远程 | 访问服务器提供的 WASM 页面，临时登录，触屏或键盘使用 | 同源 HTTP API，与同一服务器同一账号共享状态。浏览器按需适配媒体、正文与辅助技术 |

每个系统与架构下载一个包，含可独立运行的 desktop 与 server。服务进程不加载 GUI，服务器可配置 SQLite、PostgreSQL 或 MariaDB。两种桌面模式在应用内切换，连接远端无需给电脑开共享目录、连接服务器数据库或启动本机服务。

## Capabilities

### New Capabilities

- [runtime-modes](specs/runtime-modes/spec.md) 定义单包双入口、离线本机、统一界面、浏览器底线与替换条件。
- [remote-client](specs/remote-client/spec.md) 定义服务器身份、账号会话、媒体流、权限、跨端接管及断线恢复。
- [storage-portability](specs/storage-portability/spec.md) 定义三种数据库的等价行为、迁移与恢复。
- [extension-contract](specs/extension-contract/spec.md) 按 Playnite 产品能力定义跨端插件、动作、设置、生命周期与隔离边界。Lua 只负责来源。

### Modified Capabilities

无。本次修订仅限设计。现有接口、React 和用户库保持原状。

## Impact

历史实验已验证播放器切片和 Linux 无头启动。报告中保留 React 的建议已由本次产品决定更新。原生远程认证、受保护的媒体流和浏览器语义层尚未实测。后续主要成本是现有页面向 Go 迁移、系统媒体适配、服务器账户和跨端一致性。切换前先演练旧客户端兼容及回退。

**插件目标已确定。** 对齐 Playnite 的适用功能与开发者生态。建议采用一份版本化声明、MyGo 宿主控件、可选的库端受限 WASM 逻辑。NAS 提供包、账号启用、设备保存显示偏好。首期验证隔离逻辑与热更新，任意自绘和公共目录不在首期范围内。见[官方能力对照](playnite-map.md)、[统一契约和收藏夹示例](extensions.md)及[待决策事项](design.md#ui-plugin-choices)。

[架构与验收](design.md) · [远程连接契约](remote-client.md) · [三库存储](storage.md) · [分阶段任务](tasks.md)
