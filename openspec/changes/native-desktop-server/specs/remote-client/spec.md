## Purpose

同一原生桌面应用既能独立使用本机库，又能以当前账号登录远程 LightStack 服务。浏览器按相同 HTTP 业务契约访问服务器。

## ADDED Requirements

### Requirement: 明确选择和验证目标
The native client SHALL support both local and remote libraries and verify the configured server identity and API compatibility before sharing credentials.

#### Scenario: 家庭服务器挂载在子路径
- **WHEN** 用户添加带挂载前缀的 HTTPS 地址，确认实例并批准设备登录
- **THEN** 客户端按原挂载前缀访问授权和业务 API，仅显示当前主体可见的库，持续显示当前服务器、账号与库

#### Scenario: 目标改变
- **WHEN** 证书不可信、同址实例身份发生变化、请求跳往其他来源或协议版本不兼容
- **THEN** 客户端停止发送凭据和待处理请求，提示校验或升级，仍可独立进入本机资料库

### Requirement: 本机和远程数据所有权
The client SHALL isolate state by server, account, library and resource version. A remote server SHALL NOT acquire local filesystem or native execution privileges.

#### Scenario: 切换时有迟到响应
- **WHEN** 用户从服务器甲切到服务器乙、另一个账号或本机，上一会话稍后返回同名作品或任务
- **THEN** 取消旧流和请求，迟到响应不能更新当前页面、缓存、进度或收藏，已确认的远端任务仍归原主体

#### Scenario: 设置路径与上传
- **WHEN** 远端请求设置扫描目录、下载目标或上传本机内容
- **THEN** 前两项只允许服务器授权目录，上传只传用户主动选择和确认的文件，远程不能打开任意本机路径或执行命令

### Requirement: 同一 HTTP 业务权限
The server SHALL authorize each action and resource for both native and web clients and keep provider credentials, storage and jobs under server control.

#### Scenario: 收藏与来源权限分开
- **WHEN** 用户从桌面创建私人收藏和命名书签，再从浏览器以同一账号查看，随后使用仅有搜索权限的身份尝试启用来源或发起下载
- **THEN** 已确认记录在原账号可见，其他账号无法读取，越权命令在服务端被拒绝，客户端得不到来源密钥

#### Scenario: 退出和撤权
- **WHEN** 用户退出、会话失效或管理员撤销访问
- **THEN** 清理相关客户端状态，服务端撤销后拒绝旧授权，禁止用其他登录身份继续原请求，离线退出标明服务端撤销是否确认

### Requirement: 受保护媒体流
The remote client SHALL stream authorized media through the selected server while preserving range, version and revocation semantics.

#### Scenario: 跳转和恢复
- **WHEN** 原生或浏览器播放器请求非零区间、越界区间或在作品换版后恢复
- **THEN** 有权限的正确区间返回 206，非法范围返回 416，旧版本不得拼入新内容，地址和日志中无会话密钥

#### Scenario: 流中途撤权
- **WHEN** 当前主体失去媒体权限
- **THEN** 服务端终止活动流并拒绝后续 Range、轨道和封面请求，客户端收到拒绝后停止播放和清理可控缓冲

### Requirement: 断线重连和幂等恢复
The owning service SHALL reject stale progress writes and reconcile ambiguous mutations without duplicating effects.

#### Scenario: 另一端主动倒退
- **WHEN** 桌面在 09:00 断线，Web 接管后确认 06:00，旧端恢复并迟交原位置
- **THEN** 服务端保留 06:00，桌面提示已在另一端续播，重新取得写权限前不能覆盖，其他剪辑与用户记录不变

#### Scenario: 断线且没有其他设备接管
- **WHEN** 位置尚未确认，网络恢复时原实例、账号、版本、写入代次、序号和修订仍有效
- **THEN** 客户端提交最后实际呈现的位置，确认前显示未同步，无法确认时不声称成功，不自动写入本机库

#### Scenario: 写操作结果未知
- **WHEN** 发起收藏或下载后响应丢失
- **THEN** 按原操作 ID 查询结果，拒绝跨账号查询和同键异义，重复提交不得创建第二条收藏或第二个任务
