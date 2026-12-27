## Purpose

同一套媒体库规则可以运行在独立本机和可配置的服务器数据库中。已有媒体和用户记录可核验地迁移。

## ADDED Requirements

### Requirement: 三库行为一致
LightStack SHALL default to SQLite locally and support SQLite, PostgreSQL and MariaDB on the server under the same application contract.

#### Scenario: 相同用户操作
- **WHEN** 把同一组作品、目录、用户权限、收藏、进度、书签和任务依次写入三种真实引擎并重开
- **THEN** 稳定 ID、授权结果、状态、排序、分页和领域错误一致，目录解绑不删除媒体文件

#### Scenario: 配置数据库不可用
- **WHEN** 服务启动时远端数据库不可达或结构版本不兼容
- **THEN** 明确提示修复原因，拒绝写入，禁止自动创建另一份空库

### Requirement: 事务与并发
The store SHALL keep related writes atomic, reject stale revisions and prevent duplicate effects under retries.

#### Scenario: 并发进度与重复操作
- **WHEN** 两个请求基于相同旧版本保存不同位置，或同一收藏请求提交两次
- **THEN** 进度只有一个成功，过期请求收到冲突，收藏只产生一条关系，失败事务不发布缓存变更

#### Scenario: 文件发布中断
- **WHEN** 媒体已发布但绑定资料和收藏的事务尚未完成时进程终止
- **THEN** 重开按操作记录核对卷和文件版本，完成可恢复步骤或报告冲突，不重复发布、不覆盖其他文件

### Requirement: 稳定检索与分页
All dialects SHALL preserve deterministic search and cursor semantics under the same revision.

#### Scenario: 同时间、跨页和中文筛选
- **WHEN** 用同一中文关键词和标签查询同一修订中的多个同时间条目
- **THEN** 三库返回相同顺序，没有遗漏或重复，后续修订会让旧游标失效

### Requirement: 可恢复升级
Migrations SHALL verify schema versions, preserve existing user data and support checked recovery after interruption.

#### Scenario: 旧快照导入和重试
- **WHEN** 对不可变旧库快照执行导入，在半途失败后再次执行
- **THEN** 完成前不切换原库，校验目录身份、进度、历史、书签和收藏关系，导入无重复，禁止静默重绑离线盘

#### Scenario: 结构变更中断
- **WHEN** DDL 已部分提交，或者新版本已写入进度后需回退
- **THEN** 禁止用过时快照覆盖新数据，按迁移日志和结构校验恢复，无法安全还原时停止写入并提示
