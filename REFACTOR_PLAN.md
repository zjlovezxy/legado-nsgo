# `legado-E` (阅读Sigma) NSGo 重构技术方案与实施计划

> 本文档基于对原项目 [`Luoyacheng/legado-E`](https://github.com/Luoyacheng/legado-E)（Kotlin / Android）、UI 设计稿 `/Users/zhangjun/Applications/scenara/阅读` 以及开发构建主机 `pi`（Debian 13 x64、Go 1.27.4、NSGo `v0.1.1`）的实际调研编写，作为后续在 `pi` 主机上开展编码重构的蓝图。

---

## 1. 项目背景与重构目标

### 1.1 原项目分析 (`Luoyacheng/legado-E`)

`legado-E`（又名 **阅读Sigma**）是开源阅读软件 `Legado 3.0` 的延续维护版本，仓库包含约 2093 个文件，主要采用 Kotlin 编写并重度耦合 Android 生态（Room、OkHttp、Cronet、ExoPlayer、Rhino、Jsoup、Android Views）。

原项目的核心资产与护城河在于：
- **成熟的书源规则生态**：支持 CSS（Jsoup）、XPath、JSONPath、Regex 正则、组合规则（`&&` / `||` / `%%`）、内嵌 JS 脚本（`@js:` / `<js>`）、`{{}}` 模板插值以及 `AnalyzeUrl`（动态请求头、POST Body、分页、编码、CookieJar、并发限流）。
- **完整的阅读器能力**：网文搜索与发现、章节缓存、换源、净化替换（`ReplaceRule`）、本地 TXT（含 `TxtTocRule` 智能分章）与 EPUB 解析、简繁转换、书签与阅读记录统计。
- **订阅与多媒体扩展**：RSS / 自定义 `RssSource` 订阅阅读、在线 HTTP TTS 听书、有声书、漫画（图片源）以及 `legado-E` 新增的口令分享导入和视频/弹幕扩展。

### 1.2 重构目标 (`legado-nsgo`)

使用纯 Go 语言与 **NSGo (`github.com/nsgo-dev/nsgo`)** 原生跨平台 UI 框架，从零构建高性能、低内存、单代码库跨端运行的新一代阅读器 **`legado-nsgo`**：
- **核心兼容**：100% 兼容 Legado 3.0 社区现有的书源（`BookSource`）、订阅源（`RssSource`）、净化规则（`ReplaceRule`）、TXT 目录规则（`TxtTocRule`）与备份 JSON 格式，支持直接导入与口令导入。
- **原生跨端**：一套 Go 代码覆盖桌面与移动端（Linux / macOS / Windows / Android / Web），消除 Android 专属依赖。
- **视觉升级**：以 `/Users/zhangjun/Applications/scenara/阅读` 为视觉基准，采用暖纸感阅读美学，同时针对实际业务功能补齐必需的交互页面与桌面端宽屏适配。

### 1.3 `pi` 主机开发与构建环境（实测基线）

经 `go tool nsgo doctor` 实测，`pi` 主机（`192.168.0.26`）具备如下开箱即用的研发能力（参考同主机已有项目 `~/zy-nsgo` 的 `nsgo.yaml` 与 `modernc.org/sqlite` 工程实践）：

| 维度 | 实测情况 | 说明 |
| --- | --- | --- |
| 系统与工具链 | Debian GNU/Linux 13 (trixie) x64，Go `1.27.4`，`git`，`node v26.13.1`，`python3` | 通过 `go tool nsgo` 调用 NSGo CLI |
| 本地图形环境 | GTK 4、Pango、Cairo 已就绪 | 可直接在 `pi` 上运行 `linux_x64` 与 `web` |
| 交叉编译能力 | `linux_x64`、`linux_arm64`、`macos_arm64`、`macos_x64`、`windows_x64`、`windows_arm64`、`android_arm64`、`harmonyos`、`web` | 均已显示 `✓`，零 CGo 可直接产出多端二进制/包 |
| 缺失工具链（非阻塞） | 无 Xcode（iOS/tvOS/watchOS 需在 macOS 构建）、无 Android NDK（仅 `android_x64` 模拟器需要，`android_arm64` 真机可直接编译） | 移动端真机打包可编译，运行验证需接入设备或在 Mac 完成 |
| 本地验证能力 | `go test ./...`、无头 UI 测试 `go tool nsgo test`（`nsgotest`）、`linux_x64`、`web` | 适合在 `pi` 上做全自动 TDD 与无头 UI 回归 |

---

## 2. 原项目功能盘点与取舍策略 (Scope & Compatibility)

为控制重构复杂度并确保首版可用性，将 `legado-E` 的功能划分为 P0 / P1 / P2 三个优先级：

| 优先级 | 模块 | 包含功能 | 兼容与取舍说明 |
| --- | --- | --- | --- |
| **P0 核心兼容** | 书源与导入导出 | `BookSource` JSON 导入/导出、URL 导入、口令分享编解码、分组管理 | 字段名与 `legado-E` 完全一致 |
| **P0 核心兼容** | 规则引擎 | CSS、XPath、JSONPath、Regex、`&&`/`||`/`%%` 组合、`##regex##replace`、`@js:` / `<js>`、`{{}}` 模板、`AnalyzeUrl`、CookieJar | 必须覆盖 90%+ 社区主流文本书源 |
| **P0 核心兼容** | 找书与阅读 | 全源聚合搜索、发现（Explore）、书籍详情、目录、正文抓取与本地缓存 | 支持并发搜索与取消 |
| **P0 核心兼容** | 书架与本地书 | 书架网格/列表、分组筛选、最近阅读续读、本地 TXT（兼容 `TxtTocRule`）、与 EPUB 导入 | 纯 Go 解析，无需外部库 |
| **P0 核心兼容** | 阅读器与净化 | 滚动阅读、上下章节预加载、字号/行距/段距/边距/主题/夜间模式、净化替换规则（`ReplaceRule`） | 优先保证阅读流畅度与排版稳定 |
| **P0 核心兼容** | RSS 订阅 | `RssSource` 与标准 RSS/Atom 解析、未读计数、文章列表与正文阅读 | 保留原生订阅阅读体验 |
| **P1 增强体验** | 调试与换源 | 书源批量测活（`CheckSource`）、单源四步调试面板（搜索→详情→目录→正文）、阅读中一键换源 | 解决书源维护痛点 |
| **P1 增强体验** | 听书与统计 | 在线 HTTP TTS 流式朗读、书签管理、阅读时长与连续天数统计、简繁转换 | 依赖纯 Go 音频或平台音频能力 |
| **P1 增强体验** | 同步与跨端 | WebDAV 备份/恢复、内置局域网 Web 服务（传书/编辑书源）、桌面端左侧栏+双栏自适应布局 | 发挥跨端优势 |
| **P2 延后扩展** | 富媒体源 | 漫画（图片源 `type=2`）、有声书（音频源 `type=1`）、文件下载源（`type=3`）、视频与弹幕（`legado-E` 新增） | 预留 `BookType` 枚举与接口，P2 接入 |
| **P2 延后扩展** | 特殊依赖 | 强依赖 `webView: true` 渲染的反爬书源、Android 桌面小组件、`ContentProvider`、系统通知栏媒体控制 | 对 `webView` 源先提示降级，后续可通过外置无头浏览器代理可选支持 |

---

## 3. 总体架构与技术选型（纯 Go，零 CGo）

### 3.1 分层架构图

```mermaid
flowchart TB
    subgraph UI["UI 层 (NSGo Native Views)"]
        Screens["页面视图: 书架 / 阅读器 / 书源 / 订阅 / 设置 / 搜索与详情"]
        Comp["Scenra 风格组件库 & 响应式导航 (Mobile TabBar / Desktop Sidebar)"]
        Theme["暖纸 / 夜间 / 护眼主题 Token"]
    end

    subgraph State["应用状态层 (Reactive Signals & Controllers)"]
        AppState["AppState 全局状态容器"]
        ShelfCtrl["Bookshelf / Search / Reader Controller"]
        SourceCtrl["Source / Debug / RSS / Sync Controller"]
    end

    subgraph Engine["领域引擎层 (Pure Go)"]
        Rule["RuleEngine: CSS / XPath / JSONPath / Regex / Goja JS 沙箱"]
        WebBook["WebBook: 搜索 / 发现 / 详情 / 目录 / 正文"]
        LocalBook["LocalBook: TXT 智能分章 / EPUB 解析"]
        Cleaner["ContentProcessor: 净化替换 / 简繁转换"]
        RSS["RssEngine: Feed & RssSource 解析"]
        Sync["Sync: WebDAV / 口令编解码 / 导入导出"]
    end

    subgraph Infra["持久化与网络层 (Zero CGo)"]
        SQLite["modernc.org/sqlite (本地数据库)"]
        Net["net/http + CookieJar + RateLimiter + 编码探测"]
        Cache["本地章节缓存 & 封面文件缓存"]
    end

    UI --> State
    State --> Engine
    Engine --> Infra
```

### 3.2 核心 Go 依赖选型对照表

为确保在 `pi` 主机上零 CGo 交叉编译至全平台，全部核心库均选用纯 Go 实现：

| 能力领域 | `legado-E` 原技术栈 | `legado-nsgo` 选型 | 选型理由 |
| --- | --- | --- | --- |
| UI 框架 | Android Views / Material | `github.com/nsgo-dev/nsgo` (`core`, `ui`, `desktop`, `nsgotest`) | 原生控件渲染、Signals 细粒度响应、Flex/Grid 布局 |
| 本地数据库 | Room (SQLite) | `modernc.org/sqlite` | 纯 Go 实现，无 CGo，已在 `zy-nsgo` 验证可跨端编译 |
| HTTP 与连接 | OkHttp + Cronet | 标准库 `net/http` + 自定义 `CookieJar` + 站点级令牌桶限流 | 支持超时、重定向追踪、自定义 Header、TLS 配置 |
| 编码识别与转换 | CharsetDetector | `golang.org/x/text/encoding` + `golang.org/x/net/html/charset` | 自动处理 GBK / GB18030 / Big5 / UTF-16 网页 |
| HTML / CSS 解析 | `org.jsoup:jsoup` | `github.com/PuerkitoBio/goquery` | 类 jQuery 选择器，需封装支持 Legado 扩展语法（`@text`, `@html`, `@ownText`, `@href`, `.0`, `.-1` 等） |
| XPath 解析 | `JsoupXpath` | `github.com/antchfx/htmlquery` + `xmlquery` | 纯 Go XPath 1.0，支持 HTML/XML/RSS 节点抽取 |
| JSONPath 解析 | `jayway/json-path` | `github.com/PaesslerAG/jsonpath`（或自研轻量兼容封装） | 兼容 Legado 常见的 `$.data[*].name` 与 `$..list` 提取 |
| 正则引擎 | `java.util.regex` | 标准库 `regexp` + `github.com/dlclark/regexp2` | `regexp2` 支持前后查找（lookahead/lookbehind），兼容 PCRE 书源正则 |
| JS 脚本引擎 | `rhino-android` | `github.com/dop251/goja` | 纯 Go ES5/ES6 引擎，支持 `Interrupt` 中断机制防止死循环 |
| EPUB 解析 | `epublib-core` | 标准库 `archive/zip` + `encoding/xml` 自研轻量解析器 | 解析 `META-INF/container.xml`、`content.opf`、NCX/NAV 目录及 XHTML 正文 |
| 简繁转换 | `hanlp` | 纯 Go 轻量 OpenCC 词表或单字/词组映射库 | 体积可控、无外部二进制依赖 |
| 备份恢复 | Sardine / 文件系统 | 标准库 `net/http` 实现轻量 WebDAV 客户端 + `archive/zip` | 支持 PUT/GET/MKCOL/PROPFIND 基本协议即可 |

---

## 4. 目录结构规划 (`/root/legado-nsgo`)

遵循同主机 `~/zy-nsgo` 的简洁结构与 `nsgo` 约定，项目规划如下：

```text
/root/legado-nsgo/
├── REFACTOR_PLAN.md              # 本重构计划文档
├── go.mod                        # Go 1.27+，依赖 nsgo、modernc.org/sqlite、goja、goquery 等
├── nsgo.yaml                     # NSGo 构建配置（linux/macos/windows/android/web）
├── main.go                       # 应用入口、数据库与服务初始化、桌面窗口生命周期
├── app.go                        # AppState 全局响应式状态与控制器编排
├── internal/
│   ├── model/                    # 与 Legado 3.0 1:1 对齐的数据实体与 JSON Tag
│   │   ├── book.go               # Book, BookChapter, BookGroup, Bookmark, ReadRecord
│   │   ├── book_source.go        # BookSource 及 ruleSearch/Explore/BookInfo/Toc/Content
│   │   ├── rss.go                # RssSource, RssArticle, RssStar
│   │   ├── rule.go               # ReplaceRule, TxtTocRule, HttpTTS
│   │   └── config.go             # 阅读排版设置、主题配置、WebDAV 配置
│   ├── store/                    # Pure-Go SQLite 持久化层
│   │   ├── db.go                 # 连接池、WAL 模式、Schema Migration
│   │   ├── book_dao.go           # 书架、章节、书签、阅读记录 CRUD
│   │   ├── source_dao.go         # 书源、分组、调试状态 CRUD
│   │   ├── rss_dao.go            # 订阅源、文章未读状态 CRUD
│   │   └── rule_dao.go           # 净化规则、TXT 目录规则、Cookie、Settings
│   ├── netx/                     # 网络请求与 AnalyzeUrl 解析
│   │   ├── client.go             # HTTP Client、编码探测、代理、重定向
│   │   ├── cookie_jar.go         # SQLite 持久化 CookieJar
│   │   ├── rate_limit.go         # 解析书源 concurrentRate（如 "1/1000"）并限流
│   │   └── analyze_url.go        # Legado URL 模板（url,{method,body,headers,charset}、分页）
│   ├── rule/                     # Legado 规则引擎核心
│   │   ├── analyzer.go           # RuleAnalyzer 入口：规则拆分、&&/||/%%、##替换、{{}}插值
│   │   ├── css.go                # Goquery + Legado 语法糖（@text/@attr/索引切片/!排除）
│   │   ├── xpath.go              # XPath 抽取封装
│   │   ├── jsonpath.go           # JSONPath 抽取封装
│   │   ├── regex.go              # Regexp2 抽取与分组替换
│   │   └── js_runtime.go         # Goja 沙箱、超时控制与 `java.*` 桥接函数集
│   ├── book/                     # 书籍业务层
│   │   ├── web_book.go           # Search / Explore / BookInfo / ChapterList / Content
│   │   ├── local_txt.go          # TXT 编码检测 + TxtTocRule 智能分章
│   │   ├── local_epub.go         # EPUB OPF/NCX/XHTML 解析与图片资源提取
│   │   ├── processor.go          # 净化替换（ReplaceRule）、分段排版、简繁转换
│   │   └── cache.go              # 章节内容文件缓存与预下载调度器
│   ├── rss/                      # 订阅引擎
│   │   ├── feed.go               # 标准 RSS 2.0 / Atom 解析
│   │   └── rss_source.go         # Legado 自定义 RssSource 抓取与列表/正文解析
│   ├── tts/                      # 听书模块
│   │   └── http_tts.go           # HttpTTS 规则请求与播放队列控制
│   ├── sync/                     # 导入导出与同步
│   │   ├── codec.go              # 书源 JSON / URL / legado-E 口令分享编解码
│   │   └── webdav.go             # WebDAV 备份上传、列表与恢复
│   └── ui/                       # NSGo 视图层（基于 Scenra 设计系统）
│       ├── theme/                # 色彩、字体、圆角、阅读主题定义
│       ├── components/           # 通用组件：TabBar、Sidebar、BookCard、SourceRow、FeedRow、Modal
│       └── screens/              # 各主页面与二级页面实现
└── testdata/                     # 离线 HTML/JSON 书源 Fixture 与样例书籍用于单测
```

---

## 5. 数据模型与 SQLite 存储设计

### 5.1 核心数据库表结构

全部存储于本地 `data.db`（开启 `WAL` 模式与外键约束）：

| 表名 | 用途 | 关键字段 |
| --- | --- | --- |
| `books` | 书架书籍 | `book_url` (PK), `toc_url`, `origin`, `origin_name`, `name`, `author`, `cover_url`, `intro`, `kind`, `type`, `group_id`, `latest_chapter_title`, `dur_chapter_index`, `dur_chapter_title`, `dur_chapter_pos`, `dur_chapter_time`, `total_chapter_num`, `last_check_time` |
| `book_chapters` | 书籍目录 | `book_url`, `index`, `url`, `title`, `is_volume`, `start_offset`, `end_offset` (本地 TXT 偏移), PK `(book_url, index)` |
| `book_groups` | 书架分组 | `group_id` (PK), `group_name`, `order_idx`, `show` |
| `bookmarks` | 书签与笔记 | `id` (PK), `book_url`, `chapter_index`, `chapter_title`, `content`, `created_at` |
| `read_records` | 阅读统计 | `date` (PK, YYYY-MM-DD), `book_name`, `read_seconds` |
| `book_sources` | 书源库 | `book_source_url` (PK), `book_source_name`, `book_source_group`, `book_source_type`, `enabled`, `enabled_explore`, `custom_order`, `respond_time`, `weight`, `last_update_time`, `raw_json` (完整保留原 JSON 防止字段丢失) |
| `rss_sources` | 订阅源 | `source_url` (PK), `source_name`, `source_group`, `enabled`, `sort_url`, `raw_json` |
| `rss_articles` | 订阅文章 | `origin`, `link`, `title`, `pub_date`, `description`, `content`, `read`, PK `(origin, link)` |
| `replace_rules` | 净化规则 | `id` (PK), `name`, `group`, `pattern`, `replacement`, `scope`, `is_regex`, `is_enabled`, `order_idx` |
| `txt_toc_rules` | TXT 目录规则 | `id` (PK), `name`, `rule`, `example`, `enabled` |
| `http_tts` | 在线朗读配置 | `id` (PK), `name`, `url`, `content_type`, `concurrent_rate`, `raw_json` |
| `cookies` | 持久化 Cookie | `url` (PK), `cookie` |
| `settings` | 全局键值对 | `key` (PK), `value` |

### 5.2 JSON 兼容性设计原则

- `internal/model` 中所有导入/导出结构体的 JSON Tag **严格保持与 `legado-E` Kotlin `data class` 字段名一致**（例如：`bookSourceUrl`、`bookSourceName`、`ruleSearch`、`ruleBookInfo`、`ruleToc`、`ruleContent`、`ruleExplore`、`enabledCookieJar`、`concurrentRate`）。
- 数据库 `book_sources` 表同时保存常用索引列和 `raw_json`，保证用户导入的第三方书源即便包含 `legado-E` 的冷门扩展字段（如 `loginUi`、`coverDecodeJs`、`variableComment`），在导出时也能无损原样吐出。

---

## 6. UI/UX 设计方案（基于 Scenra 设计稿并结合功能调整）

### 6.1 视觉系统提炼 (`/Users/zhangjun/Applications/scenara/阅读`)

从设计稿文件（`bookshelf.scenra`、`reader.scenra`、`book-sources.scenra`、`subscriptions.scenra`、`settings.scenra` 及 `components/*.scenra`）中提炼统一设计 Token：

| 设计维度 | Scenra 设计规范 | NSGo 实现与扩展调整 |
| --- | --- | --- |
| 主题色板 | 页面底色 `#f7f4ee`、阅读纸面 `#f5efe2`、主强调色 `emerald-700`/`emerald-600`、文字 `stone-900`/`stone-700`/`stone-400`、异常 `rose-500`、卡片 `#ffffff` | 建立浅色（暖纸）、夜间（深炭 `#18181b` + `#a1a1aa`）、护眼（柔绿 `#dce8dc`）、跟随系统四套内置主题 |
| 卡片与层级 | `rounded-2xl bg-white shadow-sm`；胶囊筛选 `rounded-full`（选中 `stone-900` 白字，未选 `bg-white/80`） | 在 NSGo `core.View` + `ui` 中封装统一 `Card`、`FilterPill`、`Badge`、`SectionList` 组件 |
| 导航结构 | 底部 4 Tab（`tab-bar.scenra`）：`书架`、`书源`、`订阅`、`设置` | **响应式适配**：窄屏（手机/小窗）使用底部 4 Tab；宽屏桌面端（如宽度 >= 840px）自动切换为**左侧固定导航栏 + 右侧主内容区/双栏视图** |
| 封面占位 | 渐变色矩形封面（`from-amber-600 to-stone-900` 等）+ 书名叠加 | 优先展示真实书籍封面图（异步加载与本地缓存），无封面或加载失败时优雅降级为 Scenra 渐变封面 |

### 6.2 逐页设计保留与功能调整映射

1. **书架页 (`bookshelf.scenra`)**
   - **保留**：顶部“书架”大标题与搜索/更多按钮；状态筛选胶囊（`全部` / `在读` / `更新` / `分组`）及排序/视图切换图标；“最近阅读”横幅续读卡片（显示上次章节与阅读进度条）；3 列封面网格。
   - **调整与补齐**：
     - 右上角 **搜索按钮** 跳转至独立的「全源聚合搜索 + 发现（Explore）」页面；
     - 右上角 **更多按钮** 提供「导入本地 TXT/EPUB」、「列表/网格视图切换」、「检查书架更新」、「分组管理」；
     - 书卡增加右上角更新未读红点/角标（对应筛选“更新”），支持长按（移动端）或右键（桌面端）弹出上下文菜单（详情、换源、缓存后续章节、移动分组、移出书架）。

2. **阅读器页 (`reader.scenra`)**
   - **保留**：沉浸式 `#f5efe2` 暖纸底色、章节标题与正文宽松行距（`leading-7`）、点击中部区域显隐上下工具栏、底部进度条（`第 X / Y 章` + 百分比）及 4 个快捷入口（`目录`、`听书`、`夜间`、`字号`）。
   - **调整与补齐**：
     - 顶部栏右侧书签与更多按钮实现实际功能：一键添加/取消书签、弹出菜单支持「换源」、「净化规则开关」、「缓存章节」、「查看原网页链接」；
     - 底部 `目录` 打开侧滑/模态抽屉（支持目录列表 + 书签列表双 Tab、倒序排列、快速跳转）；
     - 底部 `字号` 展开完整排版设置面板（字号、行距、段距、左右边距、主题色切换、滚动/翻页模式切换）；
     - 底部 `听书` 呼出 HTTP TTS 朗读控制条（播放/暂停、语速、定时、引擎切换）；
     - 桌面端增加键盘快捷键支持（`←`/`→` 或 `Space` 翻页/滚动、`Esc` 返回、`F` 全屏）。

3. **书源管理页 (`book-sources.scenra`)**
   - **保留**：副标题统计（`N 个分组 · M 个书源`）与排序切换；搜索框；按分组可折叠的白色卡片组；每行显示图标、`可用`（绿色）/`失效`（红色）状态及更新时间；底部虚线“新建分组”入口。
   - **调整与补齐**：
     - 顶部更多/操作栏支持「本地 JSON 文件导入」、「网络 URL 导入」、「口令导入/导出」、「批量校验书源（CheckSource）」与「删除失效源」；
     - 每条书源增加启用开关，点击行进入「书源详情/编辑与单源调试面板」；
     - 当书源数量较多时，内置虚拟列表/分组懒渲染防止界面卡顿。

4. **订阅页 (`subscriptions.scenra`)**
   - **保留**：顶部刷新与 `+` 添加按钮；统计摘要（`N 个订阅源 · 今日更新 M 篇`）；过滤胶囊（`全部` / `未读` / `已读`）；带图标、更新时间、未读数绿色角标（或灰色 `已读`）的订阅源列表；底部虚线“添加订阅源”行。
   - **调整与补齐**：
     - 点击订阅源进入「文章列表页」与「文章正文阅读页」（支持富文本/Markdown/图片渲染、标为已读、收藏及浏览器打开原文）ﾛ
     - 添加订阅源弹窗同时支持标准 RSS/Atom URL 与 Legado `RssSource` JSON 导入。

5. **设置页 (`settings.scenra`)**
   - **保留**：顶部“本地账号 + 今日阅读时长/连续天数 + 三栏统计数字（书架/书源/订阅）”卡片；`阅读`、`书籍与订阅`、`其他` 三段式设置卡片。
   - **调整与补齐**：
     - 在 `书籍与订阅` 中补充「净化替换规则管理」、「TXT 目录规则管理」、「朗读引擎 (HTTP TTS)」、「局域网 Web 服务（传书/网页端管理）」；
     - `备份与恢复` 对接本地 JSON/ZIP 导出导入及 WebDAV 云端同步配置页；
     - `关于阅读` 展示版本、开源致谢与缓存大小清理入口。

6. **补充二级核心页面（设计稿未画但业务必需）**
   - **全源搜索与发现页**：关键词搜索（多书源并发搜索、按书名/作者聚合去重、进度条展示）+ 发现页（按书源分组展示分类榜单，如玄幻/完本/热榜）。
   - **书籍详情与换源页**：封面、书名、作者、状态、简介、最新章、加入书架/开始阅读、同书名多书源实时搜索对比与一键切换。
   - **书源编辑与调试器页**：可视化表单编辑基础信息与各阶段规则，右侧/下方实时打印搜索→详情→目录→正文四步 HTTP 请求状态码、耗时与提取结果。
   - **RSS 文章列表与阅读页**：展示订阅源下所有文章及已读状态，内置轻量文章阅读视图。

---

## 7. 核心技术难点与应对方案

### 7.1 Legado 规则引擎兼容与 JS 沙箱安全

- **难点**：社区书源大量混用 CSS/XPath/JSONPath/Regex，并通过 `&&`（全部匹配合并）、`||`（短路备选）、`%%`（交叉轮询拼接）以及 `@js:`/`<js>...</js>` 编写复杂反爬解密逻辑。
- **方案**：
  1. 严格拆分规则管道：**获取源数据 (`AnalyzeUrl`) → 列表/字段解析 (`CSS`/`XPath`/`JSONPath`/`Regex`) → 字符串正则替换 (`##pattern##replacement`) → JS 后处理 (`@js:`)**。
  2. 基于 `dop251/goja` 构建 `JsRuntime`，注入 Legado 常用全局变量（`result`、`baseUrl`、`src`、`book`、`chapter`、`source`）和 `java` 桥接方法集（`ajax`, `get`, `post`, `base64Decode`, `base64Encode`, `md5Encode`, `hexDecodeToString`, `aesDecodeArgsBase64`, `getString`, `getElements`, `getCookie`, `put`/`get` 变量存储、`log`）。
  3. 对每次 JS 执行设置 `context.WithTimeout` + `vm.Interrupt`，防止书源脚本死循环卡死 UI。
  4. 收集 20~30 个典型社区书源制作脱敏后的离线 HTML/JSON Fixture 测试集，作为 CI 回归基线。

### 7.2 编码识别、限流与反爬适配

- **难点**：大量老旧小说站采用 GBK/GB2312 编码，且对并发极度敏感（`concurrentRate` 如 `1/1000` 表示每秒最多 1 次请求）；另有极少数站开启 `webView: true` 需要浏览器渲染。
- **方案**：
  1. 网络层优先读取 `AnalyzeUrl` 显式指定的 `charset`，未指定时依次根据 HTTP `Content-Type` Header、HTML `<meta charset>` 与 `utf8.Valid` 自动回退至 `GB18030` 解码。
  2. 为每个 `bookSourceUrl` 维护独立的速率限制器与持久化 `CookieJar`，并发搜索时按池化 Worker 控制总协程数与单源 QPS。
  3. 对标记 `webView: true` 的请求，在 P0 阶段返回清晰的“暂不支持 WebView 渲染源”错误提示；在架构层面保留 `WebFetcher` 接口，后续可在 P2 阶段对接系统 WebView 或外置无头浏览器服务。

### 7.3 跨平台正文阅读体验与性能

- **难点**：超长小说（数千章、单章数万字）和本地几十 MB 的 TXT 导入必须秒开且低内存；NSGo 使用各平台原生控件绘制，不同平台文本排版度量存在差异。
- **方案**：
  1. **TXT 流式分章索引**：导入本地 TXT 时只扫描并记录每章在文件中的字节偏移 `start_offset` / `end_offset` 存入 `book_chapters`，阅读时按偏移按需 `Seek` 读取，避免全书加载进内存。
  2. **阅读器 P0 采用分段渲染的垂直滚动模式**：将单章正文按段落拆分为轻量文本节点，配合前后各 2 章内存预加载与持久化段落/偏移进度，保证在 Linux/macOS/Windows/Android 上表现高度一致；P1 再基于平台文本测量补齐左右覆盖/平滑翻页模式。

### 7.4 跨端构建与自动化测试

- 利用 `pi` 主机的 `go tool nsgo test`（`nsgotest`）编写 UI 交互测试（如导入书源 → 书架展示 → 打开阅读器 → 切换夜间模式/字号 → 验证界面文本与状态）。
- 利用 `go tool nsgo build` 一键验证多平台编译（`linux_x64`, `macos_arm64`, `windows_x64`, `android_arm64`, `web`），确保不引入任何破坏交叉编译的 CGo 依赖。

---

## 8. 分阶段实施计划 (Milestones)

| 阶段 | 周期估算 | 核心交付物 | 验收标准 (Verification) |
| --- | --- | --- | --- |
| **Phase 1：工程骨架与存储层** | Week 1 | 初始化 `/root/legado-nsgo`、`nsgo.yaml`、`internal/model`、`internal/store`（SQLite schema & DAO） | `go test ./internal/model/... ./internal/store/...` 全部通过；社区书源 JSON 往返序列化无字段丢失 |
| **Phase 2：网络层与规则引擎** | Week 2–3 | `internal/netx`、`internal/rule`（CSS/XPath/JSONPath/Regex/Goja JS）、`internal/book`（WebBook 四步抓取） | 离线 Fixture 测试集覆盖 20+ 典型规则模式通过；完成真实书源 CLI 冒烟验证（搜索→目录→正文） |
| **Phase 3：UI 框架与阅读器 MVP** | Week 4–5 | `internal/ui`（Scenra 主题与组件、4 Tab + 桌面侧栏）、书架、聚合搜索、书籍详情、阅读器（含本地 TXT/EPUB） | `go tool nsgo test` 无头 UI 测试覆盖书架→搜索→入架→阅读→切换字号/夜间完整链路；`linux_x64` 实机运行流畅 |
| **Phase 4：书源管理、调试器与净化** | Week 6 | 书源分组管理、JSON/URL/口令导入导出、批量测活（CheckSource）、单源调试面板、换源、净化替换（`ReplaceRule`） | 调试器可展示四步请求与提取结果；净化规则可实时过滤正文广告 |
| **Phase 5：RSS 订阅与设置/备份** | Week 7 | `internal/rss`（RSS/Atom + `RssSource`）、订阅列表与文章阅读、阅读统计、WebDAV 备份恢复、HTTP TTS 听书 | 订阅刷新与未读数准确；WebDAV 导出备份并在清空库后可完整恢复 |
| **Phase 6：多端适配与发布打磨** | Week 8 | 桌面端双栏优化、局域网 Web 服务、全量 `nsgotest` 回归、多目标构建验证 | `pi` 主机执行 `go tool nsgo build` 成功产出 `linux_x64`、`macos_arm64`、`windows_x64`、`android_arm64`、`web` 产物 |

---

## 9. 待确认事项 (Open Questions)

在正式进入 **Phase 1** 编码前，请确认以下 4 项决策：

1. **项目路径**：是否将新项目直接建立在 `pi` 主机的 `/root/legado-nsgo` 目录下（与 `/root/zy-nsgo` 并列）？
2. **首期目标平台优先级**：首期开发调试优先以 `pi` 本地的 `linux_x64` + `web` 为主，最终打包重点验证哪些平台（例如：`macos_arm64` + `android_arm64` + `windows_x64`）？
3. **多媒体源优先级**：是否同意首期（P0/P1）聚焦 **文本小说（网文+TXT/EPUB）+ RSS 订阅 + HTTP 听书**，而将 **漫画（图片源）与视频/弹幕源** 放在 P2 阶段扩展？
4. **代码托管**：是否需要在本地 Git 初始化后关联新建的 GitHub 仓库进行版本管理？
