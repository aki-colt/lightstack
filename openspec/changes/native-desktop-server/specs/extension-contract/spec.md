## Purpose

以 Playnite 适用功能和生态为目标，不要求插件二进制兼容。同一扩展可以为桌面和浏览器贡献一致的主题、页面和操作。管理员能检查其来源、版本与权限，禁用扩展后仍能独立使用资源库，旧作品和用户数据保持原样。

## ADDED Requirements

### Requirement: 来源与界面独立授权
Lua SHALL be scoped to source providers only. UI extensions SHALL have independent grants and runtime boundaries.

#### Scenario: 来源申请界面能力
- **WHEN** 来源脚本请求注册菜单、获取窗口桥或继承另一插件的权限
- **THEN** 宿主拒绝，已授权的来源解析仍可独立运行

### Requirement: 宿主控制界面能力
The host SHALL validate versioned contributions and render only supported, authorized elements.

#### Scenario: 相同插件跨端启用
- **WHEN** 启用兼容的主题、导航页、菜单和作品动作
- **THEN** 两端可通过键盘找到相同动作，主题遵守用户的明暗与高对比偏好，缺失可选能力时说明原因，缺失必需能力则拒绝启用

### Requirement: 按插件和用途授权
The host SHALL deny undeclared capabilities, native bridges, direct storage access and arbitrary code execution, including when invoked outside the UI.

#### Scenario: 非法请求
- **WHEN** 页面扩展尝试读取文件路径、凭据、任意地址或触发未授权下载，或解析器返回任意宿主命令
- **THEN** 宿主拒绝请求，不泄露敏感信息，不写入文件，并提供可定位扩展的脱敏错误

#### Scenario: 更新增加权限
- **WHEN** 新版本增加可访问的站点或写操作，或包内容与审核版本不符
- **THEN** 新版本不能继承许可，旧版本可继续运行或由用户停用，未经批准的版本不得激活

### Requirement: 故障隔离与撤销
Extensions SHALL support explicit disablement, bounded execution, rollback and recovery without loading extensions.

#### Scenario: 超时或禁用
- **WHEN** 解析器超时、界面描述无效或用户撤销授权
- **THEN** 停止相关任务并拒绝后续调用，移除相关入口，恢复内置外观，不影响其他扩展、基础播放、收藏或书签

#### Scenario: 恢复启动
- **WHEN** 安装更新后扩展引起重复启动失败
- **THEN** 可在不加载第三方扩展的情况下打开库、停用故障包并恢复上个兼容版本

### Requirement: 远端扩展信任边界
Remote contributions SHALL be bound to the active server, account and library. Remote configuration SHALL NOT install native code or access local grants.

#### Scenario: 远端下发不兼容贡献
- **WHEN** 服务器声明未知控件、试图覆盖登录页或请求本机目录授权
- **THEN** 拒绝相应贡献，使用内置界面继续操作，服务器不能取得本机权限

#### Scenario: 更换资料库
- **WHEN** 已启用扩展的用户切换实例或账号
- **THEN** 撤销原上下文的动作与视图，重新校验可见贡献和有效权限，不继承其他实例的许可

### Requirement: 可组合的版本化贡献
The host SHALL interpret a common versioned manifest across local desktop, remote desktop and browser. It SHALL negotiate supported features without exposing native extension execution to clients.

#### Scenario: 相同包在不同平台打开
- **WHEN** 同一扩展声明主题、导航页、主菜单、上下文菜单、详情字段、顶部命令、设置和列表
- **THEN** 三种模式共用声明与动作。窄屏可通过替代入口访问，支持触控、键盘与读屏，缺可选能力时回落内置布局，缺必需能力时拒绝启用

#### Scenario: 受信的包仍包含无效内容
- **WHEN** 包中出现越界路径、重复标识、未知权限、失效动作引用、超限布局或试图覆盖登录页的主题
- **THEN** 在激活前拒绝无效包，保留上个有效版本，身份确认和恢复入口可用

### Requirement: 分开管理可用性、授权和偏好
The host SHALL separate instance availability, account enablement and device settings, and SHALL NOT promote device preferences to account defaults.

#### Scenario: NAS 发布后账号自行启用
- **WHEN** 管理员提供已审核包，甲账号启用而乙未启用
- **THEN** 甲的远程桌面及浏览器可见兼容入口，乙和本机独立库不继承甲的权限与私有数据

#### Scenario: 浏览器设置密度
- **WHEN** 甲在浏览器改为紧凑密度并把账号排序改为标题
- **THEN** 桌面刷新后按标题排序且保留原桌面密度，浏览器密度只保存在本设备，账号接口拒绝设备字段

### Requirement: 菜单动作只移除选中的作品收藏关系
The host SHALL bind an unlink command to one current work membership, verify the preview and authorization at commit, and preserve all other relationships and media.

#### Scenario: 同一作品在两个夹中
- **WHEN** 作品 W 在 A 和 B 中分别有 M1、M2，用户从 A 中选择并确认移除 M1
- **THEN** 仅 M1 消失，M2、W、两个夹、媒体字节、封面、阅读位置、播放进度和书签保持不变，客户端按 ID 回读

#### Scenario: 最后一条收藏和不同目标类型
- **WHEN** W 只剩最后一条有效收藏关系
- **THEN** 移除后只取消收藏。此命令拒绝文件夹实体、未绑定父夹的作品 ID、多选及其他账号的关系

#### Scenario: 同一父夹有多个访问入口
- **WHEN** A 同时经两个上级入口可访问，用户从任一入口预览移除 A 中的 W
- **THEN** 宿主说明两处都会反映 A 的变更，提交后两个上级入口仍在，其他父夹中 W 的收藏保持不变

#### Scenario: 确认失效与重复提交
- **WHEN** 预览后关系被移除再加回、授权撤销、影响范围变化或插件版本更换
- **THEN** 原确认不能移除新关系。对已成功操作的授权重试只返回同一回执，不再次写入，重连时不自动创建新操作

### Requirement: 业务逻辑与界面隔离
Custom extension logic SHALL run only in a bounded executor at the library owner. All mutations SHALL pass through authorized Go use cases.

#### Scenario: 远端请求扩展计算
- **WHEN** 客户端打开需要逻辑模块的页面或提交动作建议
- **THEN** NAS 仅返回裁剪后的结果与声明，不发送执行模块，不启动 GUI，客户端没有第三方脚本、系统路径或数据库访问权

#### Scenario: 导入与元数据
- **WHEN** 扩展返回重复导入候选、已锁定字段和需要下载的封面
- **THEN** Go 做去重和权限核验，不覆盖人工锁定字段，不授权插件直接联网、执行 SQL 或写入文件，三种数据库结果一致

#### Scenario: 事件故障
- **WHEN** 库事务失败、提交后重复投递事件，或逻辑处理超时、递归触发、内存超限
- **THEN** 回滚事务不发成功通知，已提交的副作用不重复，失控模块被终止，基础播放和其他扩展可继续，停用后不得继续处理私有事件

### Requirement: 作者工具和可回退分发
The extension contract SHALL provide validation, compatibility checks, independent package and settings lifecycles, and a recovery path.

#### Scenario: 升级失败及移除
- **WHEN** 作者校验通过的包安装后，新版配置迁移失败或新增权限未获批
- **THEN** 旧包和兼容配置仍可用。卸载只移除扩展与其授权，清除私有设置需单独确认，保留用户资料库和所有作品
