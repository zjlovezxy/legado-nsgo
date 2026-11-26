# 阅读 · Legado Go

用 Go 重写的「阅读」(Legado / 阅读 Sigma) 客户端。**纯 Go、零 CGo**，一套代码同时构建 Linux / Android / Windows / macOS，界面用 [NSGo](https://github.com/nsgo-dev/nsgo) 的原生渲染引擎绘制。

目标是完整吃下 Legado 3.0 的生态：书源 JSON、订阅源、净化规则、TXT 目录规则、备份文件都能直接导入导回，不需要任何转换。

## 现在能做什么

- **书源**：导入 Legado 书源 JSON（单条、数组、订阅链接、本地文件），分组筛选、启用/停用、删除、**在线调试**（拉取搜索地址并展示原始响应）。
- **搜索**：全部启用书源并发检索（最多 6 路），结果边到边显示，一键加入书架。
- **书架**：分组、继续阅读卡片、阅读进度条、删除。
- **阅读**：目录（分卷/分页 up to 50 页）、上一章/下一章、正文净化（替换规则、广告行清理）、章节缓存、进度保存、字号与行距可调。
- **本地 TXT**：导入后按「第 N 章 / Chapter N / 1、」等规则切章（支持自定义 `TxtTocRule`），UTF-8/GBK/Big5 自动识别。
- **订阅**：RSS 2.0 / Atom 解析，未读点、按源筛选、HTML 描述转段落、正文抓取。
- **设置**：浅色/深色/护眼/跟随系统、正文字号、行间距、阅读统计、备份导出/导入、WebDAV 上传/下载、清除章节缓存。

## 规则兼容

`internal/rule` 实现了 Legado 的规则 DSL：

| 写法 | 含义 |
| --- | --- |
| `@css:` / 裸选择器 | CSS 选择器，支持 `.0` `.-1` `.1:3` `!0` 索引与 `> + ~` 组合 |
| `@XPath:` / `//` | XPath（绝对或相对） |
| `$.data.list` / `@Json:` | JSONPath，列表项内自动相对取值 |
| `:` / `@regex:` | 正则，优先取第一捕获组 |
| `@js:` / `<js>…</js>` | goja 执行，`java.*`、`cookie`、`key`/`page`/`baseUrl`/`result` 等全局变量 |
| `&&` / `\|\|` / `%%` | 合并 / 取首个非空 / 交错 |
| `rule##pat##repl` | 正则替换，支持 `$1` |
| `{{key}}` `{{page}}` `${…}` | URL 与字符串插值 |

## 构建

需要 Go 1.26+ 与 NSGo（随 `go.mod` 的 tool 依赖自动获取）。

```bash
export PATH=/usr/local/go/bin:$PATH

# 桌面调试（原生窗口，热重载）
go tool nsgo dev -target native

# 构建
go tool nsgo build -target linux_x64     -output dist
go tool nsgo build -target android_arm64 -output dist   # 生成 dist/releases/app-<ver>-android-arm64.apk
go tool nsgo build -target windows_x64   -output dist
go tool nsgo build -target macos_arm64   -output dist
go tool nsgo build -target all           -output dist
```

Android 安装：`adb install -r dist/releases/app-0.1.0-android-arm64.apk`。上架前在 `nsgo.yaml` 的 `sign.keystore` 填自己的签名。

## 测试

```bash
go test ./internal/...        # 规则引擎、存储、书源流水线
```

`internal/book/live_test.go` 会连本地演示站点跑完整的「搜索 → 详情 → 目录 → 正文」，先把演示站点跑起来：

```bash
python3 testdata/demo_site.py &      # http://127.0.0.1:8099
go test ./internal/book -run TestDemoSourcePipeline -v
```

演示书源在 `testdata/demo_source.json`，可用来验证新写的规则：

```bash
go run ./tools/seed ~/.local/share/dev.legadogo.app/legado.db testdata/demo_source.json
```

## 目录

```
main.go            应用入口、窗口与数据库位置
app.go             状态层：搜索/书架/阅读/书源/订阅/设置的编排
app_data.go        主题、备份、WebDAV、工具函数
ui_root.go         外壳：顶栏、标签页切换、底部导航
ui_shelf.go        书架与搜索结果
ui_reader.go       阅读器、目录、RSS 文章
ui_sources.go      书源管理与调试
ui_rss.go          订阅列表
ui_settings.go     设置
internal/model     Legado 数据结构（书、书源、订阅、规则、设置）
internal/store     SQLite 存储（modernc，无 CGo）
internal/netx      HTTP 客户端、Cookie 罐、限速、编码识别、URL 规则
internal/rule      规则引擎（CSS/XPath/JSONPath/正则/JS）
internal/book      搜索/详情/目录/正文、TXT 分章、净化
internal/rss       订阅抓取与解析
internal/backup    Legado 兼容备份导入导出
internal/sync      WebDAV 客户端
```

## 说明

- 本项目只做客户端，不提供、不内置任何书源或内容；书源请自行导入。
- 数据库位于 `~/.local/share/dev.legadogo.app/legado.db`（Linux）等平台数据目录下。
