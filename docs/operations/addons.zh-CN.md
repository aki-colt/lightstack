# LightStack 扩展

[English](addons.md)

## 安装主题

打开「设置 → 主题扩展 → 浏览主题」，预览后选择「安装并启用」。离线时选择「从 ZIP 安装」，选中主题发行页的安装包，安装后点「启用」。例如[白玉楼](https://github.com/aki-colt/lightstack-hakugyokurou-theme/releases/latest)，请选主题 ZIP，勿选源码压缩包。播放时可点击左上角标志切换主题。

桌面端按资料库和账号保存在本机，连接远程库时也一样。网页端主题和启用选择保存在服务端当前账号下，其他浏览器重新登录或刷新即可读取。明暗模式各设备独立。最多保存五个主题，可回滚最近一次更新。恢复默认与卸载均不影响媒体和其他账号。

独立桌面端或服务端按需访问[官方索引](https://github.com/aki-colt/lightstack-addons)。使用 `-addons=` 禁用在线浏览，或用 `-addons https://example.org/catalog/index.json` 指定可信镜像。远程客户端跟随服务端。仅回环 IP 允许 HTTP。地址必须以 `/index.json` 结束，不能含凭据、重定向、查询串和片段。

索引采用 schema 1 和 SHA-256，资源可用同目录文件名或固定提交的 GitHub Raw 地址。API 范围精确匹配 `>=1.0.0 <2.0.0`，宿主范围为 `>=0.0.2 <1.0.0` 或旧版 `>=0.0.1 <1.0.0`。ZIP 最多 256 KiB，仅包含 manifest.json（最多 16 KiB，一条索引记录，Package.URL 指向 theme.json 并提供其摘要）和 theme.json（最多 192 KiB）。线上索引校验整个 ZIP，仍兼容旧 JSON 主题。图标为 PNG，每张最多 128×128、24 KiB。摘要可验证文件一致性，不代表发布者签名，请从可信来源安装。

### 主题可定义的内容

宿主按用途解析资源，缺省项继承默认值。浅色与深色各自支持正文、次要文字、强调色前景和边框。文字与基础底色对比至少 4.5。宿主推导悬停和焦点颜色。

| 声明 | 可用位置和选项 |
|---|---|
| Icons | `brand`、`nav.folders`、`nav.library`、`nav.collections` |
| Backgrounds | `library.header` 和固定 5% 透明度的 `library.canvas`。不覆盖阅读和播放画面 |
| Type | 正文与标题的本机字族、字号和标题字重。serif 别名请求系统衬线字，缺字时由平台回退 |
| Layout | 标签页横排或竖排、封面在前或在后、内容宽度、封面宽度、卡片间距、边框、圆角、导航和页眉尺寸 |

两处背景声明 theme.header，字体与组件布局声明 theme.layout。仅选择设备字体，不加载字体二进制和脚本。原有管理员配色独立保留。

### 控件样式

可选的 `Controls` 声明需要 `theme.layout`，PNG 图标声明需要 `theme.icons`。原生和浏览器共用控件模板。下面的主题包片段会在有搜索图标时把它放在输入框右侧，给文字留出空间。

```json
{"Controls":{"search":{"Face":"paper","Focus":"surface","Border":1,"IconSide":"trailing","IconSize":20},"upload":{"Face":"accent","Hover":"shade","Pressed":"tint","Weight":600}}}
```

| 用途 | 宿主模板与可选图标 |
|---|---|
| `button primary tool toolbar upload filter` | 带文字的操作和工具栏。图标有 `action.upload`、`action.filter`，发现页签可使用 `nav.discovery` |
| `input search select check form` | 单行、密码、多行、自动补全、选择、勾选与表单容器。搜索继承输入框样式，内嵌 `action.search` |
| `path crumb current separator row` | 磁盘、上传目标、收藏路径和树形、列表行。图标有 `path.back`、`path.up`、`path.separator`、`file.folder`、`file.document` |
| `menu dialog` | 更多、倍速、字幕菜单入口和主题弹窗。`action.menu` 可替换省略号 |
| `player transport slider` | 播放栏、播放操作和滑杆容器。图标有 `player.play`、`player.pause`、`player.mute`、`player.sound`、`player.expand`、`player.shrink` |

- 常态、悬停、焦点、按下和禁用分别用 `Face`、`Hover`、`Focus`、`Pressed`、`Disabled`，只在具有该状态的控件生效。前景与底色成对选用 `plain`、`paper`、`surface`、`muted`、`tint`、`shade`、`accent` 或 `cinema`。播放栏建议用 cinema，浅色模式也保持深底，文字随深色配色变化。
- 本机字体 `Font`，字号 `Size` 13–18，字重 `Weight` 400–700，步长 100。圆角 `Radius` 1–8，边框 `Border` 1–2，内边距 `PaddingX` 1–18、`PaddingY` 1–12，间隔 `Gap` 1–14，最小高度 `MinHeight` 24–48。零值继承。图标大小 `IconSize` 14–24，图文按钮和搜索框的 `IconSide` 可选 `leading` 或 `trailing`。
- 宿主保留点击区域、选中反馈、文本截断、媒体画面和事件处理。系统文件对话框、操作系统菜单、输入法候选窗和滑杆滑块等框架内部绘制细节不在模板范围内。旧预览版会拒绝未知字段或图标。

### 分层样式与控件模板

可选的 `Sheet` v1 需要支持样式表的预览宿主，并声明 `theme.layout`。原有 Controls 包仍可直接使用。下面的片段还需声明 `theme.icons`，并在包的 Icons 中提供 `nav.collections`、`brand`、`action.search`、`action.upload` 四个 PNG。设置按钮继承边框并加上樱花，刷新按钮沿用原来的工具样式。

```json
{
  "Sheet": {
    "Version": 1,
    "Colors": {
      "plum": {"Light": "#793C59", "Dark": "#FAC3DB"},
      "paper": {"Light": "#FFF8FA", "Dark": "#34304B"}
    },
    "Styles": {
      "base": {"Foreground": "@plum", "Background": "@paper", "Metrics": {"Border": 1}},
      "petal": {"BasedOn": "base", "BorderColor": "@plum", "Metrics": {"Radius": 3}}
    },
    "Types": {"editor": {"BorderColor": "@plum"}},
    "Roles": {"path": {"BasedOn": "base"}},
    "Pages": {"library": {"search": {"BasedOn": "base", "Metrics": {"MinHeight": 42}}}},
    "IDs": {
      "nav.settings": {"BasedOn": "petal", "Icon": "nav.collections", "Template": "icon-label"},
      "library.search": {
        "Template": "editor-icon", "States": {"focus": {"BorderColor": "@plum"}},
        "Art": {"Image": "brand", "Opacity": 15, "Align": "right", "MinWidth": 360}
      },
      "upload.choose": {"Template": "icon-above"}
    }
  }
}
```

宿主先应用默认值与 Controls，再依次应用类型 → 角色 → 页面内角色 → 组件 ID → 当前状态。每层可用 `BasedOn` 继承最多八层命名样式，只需填入想覆盖的属性。未知选择器、循环继承、缺失资源与不兼容的模板均会阻止安装。

- Types 按控件类型分组。按钮用 `button`，文本框用 `editor`，容器用 `panel`，路径文字用 `label`，勾选与下拉用 `choice`，滑杆用 `range`。角色名与 Metrics 取值见上文 Controls。
- Pages 在 `library collections folders settings discovery upload movie reader downloads devices connections login scan` 下按角色覆盖。同一角色要区分单个控件时，使用与界面语言、排列顺序无关的稳定 ID。

- `nav.refresh nav.settings nav.downloads nav.upload`
- `library.search collections.search discovery.search library.filter`
- `disk.path collections.path upload.path upload.choose upload.submit`
- `themes.dialog player.bar player.seek player.volume`

Foreground、Background 和 BorderColor 支持 `#RRGGBB` 或 `@名称`。在 `States` 下的 hover、focus、pressed、disabled 中也可指定这三项。命名颜色须同时提供 Light 和 Dark。请成对设置清晰的前景与底色，并在实际贴图上检查叠加状态。

`Icon` 和 `Art.Image` 引用包内图标或 `Sheet.Images` 中的命名资源。后者需要 `theme.icons`，最多 12 张 base64 PNG，每张不超过 256×256 和 24 KiB。整包大小限制不变，最多 16 种贴图组合、48 个颜色和 32 个命名样式。Opacity 必填，范围为 1–35%。Fit 可选 contain（默认）、cover、stretch，Align 可选 left、center（默认）、right。MinWidth 可选 1–1440 个逻辑单位，控件较窄时自动隐藏贴图。输入框保留原生文字绘制，装饰以低透明度叠加。

复合按钮可选 `icon-label`、`label-icon`、`icon-above`、`icon-below`，搜索框可选 `editor-icon`、`icon-editor`。模板只排列宿主已有部件，不能注入事件、任意视图树、绑定或脚本。

## 来源适配器

启动参数示例为 `-source openlibrary -source-addons /private/adapters`。目录应位于所有媒体和扫描目录外，仅管理员可写。账号仍需在设置中启用来源。不指定新目录时沿用内置适配器。

服务端独有的 `-lua-vm-pool-size` 默认 2，可设 1–16，所有来源和用户共用上限。实例按需创建，闲置一分钟回收。等待和解析共用 500 毫秒预算。启用来源的独立本机客户端常驻一个 VM，纯远程客户端没有本地 VM。每个请求独占实例、使用独立环境，异常时销毁。网络请求由 Go 单独处理。

管理员在本地镜像中放入 schema 1 的 `index.json`、初始为 `[]` 的 `enabled.json` 以及最多 16 个来源包。包文件使用同目录文件名，声明 `source.search` 和 `source.metadata` 两项能力，权限仅限 `network.host-allowlist`。SHA-256、ID、版本必须匹配。单包最多 4 KiB。

```json
{"ID":"org.example.books","Version":"1.0.0","Connector":"openlibrary","Lua":"return title, first(\"author_name\"), publisher, year"}
```

将 `enabled.json` 改为 `["org.example.books"]` 即可只取第一位作者。每个已授权连接器（`openlibrary`、`crossref`、`artic`）同时只用一个适配器。受限 Lua 语句返回标题、作者、出版社和年份，表达式限这四个变量、`nil`、`field("key")` 和 `first("key")`。ID、链接、翻页与授权过滤由宿主控制。暂不支持新增站点或通用脚本。

先写入新版本文件，最后原子替换索引。保留上一版文件，恢复旧索引和启用列表即可回滚。先移出启用列表，再移除索引条目和包即可卸载。宿主每两秒检查一次，运行中拒绝异常更新并保留原版本，启动时配置有误则拒绝启动。已发出的请求按原版本完成，结果不会混入新版缓存。来源由管理员安装，主题管理界面只安装主题。
