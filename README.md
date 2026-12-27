# 文件检索工具（FileScope）

一款基于 **Go + Wails v2 + SQLite** 的 Windows 桌面软件：添加本地目录后逐层建立索引，缓存每一级目录的占用大小与文件数量，快速下钻查看目录体积分布，并实时监听目录变化、自底向上增量更新统计。

- 当前版本：`0.0.1`（见根目录 `VERSION`）
- 主开发分支：`develop`
- 当前功能分支：`feature/20261227`

## 功能特性

- **添加检索目录**：选择一个或多个本地目录加入索引；自动识别根目录缺失状态并保留已有缓存。
- **逐层下钻**：文件索引路径（面包屑）+ 左侧子目录树与右侧文件列表左右并排；两栏高度随软件窗口自适应并撑满剩余空间，文件或展开的子目录较多时在各自面板内部滚动，页面本身不出现全局滚动条；目录树以当前页面目录为根节点并默认展开，根节点下默认只列出当前目录的一级子目录，点击箭头按需逐级展开（根节点可折叠）；点击子目录仅在右侧刷新显示该目录的直接文件（不改变顶部统计），再次点击该子目录或点击右侧目录标签可返回当前目录文件。面包屑显示当前定位到的完整路径，并与子目录树联动（仅作节点定位）：点击路径中的目录名会自动展开祖先节点、在树中定位并选中该节点、刷新右侧文件列表；点击当前页面目录名则返回当前目录文件。仍可通过「上一级」或点击当前页面目录之上的面包屑切换页面目录。文件列表支持按大小/名称/修改时间排序。每一级目录都展示递归总大小、直接文件大小、文件/子目录数量与最近更新时间。
- **本地缓存检索**：基于 SQLite 的目录/文件全量缓存，支持按名称模糊检索、按范围（当前根目录 / 当前目录及子目录 / 全部目录）、按类型（目录 / 文件）、按大小/名称/修改时间排序，毫秒级返回；检索结果面板高度随软件窗口自适应并撑满剩余空间，结果较多时在面板内部滚动，页面本身不出现全局滚动条。
- **实时目录监听**：使用 `fsnotify` 递归监听已添加目录。新增、修改、删除文件或文件夹时自动捕获，防抖合并后按目录对账，并把大小与数量的增量沿祖先链逐层同步到根目录。
- **变更动态**：顶部「变更动态」抽屉实时展示新增/修改/删除记录与大小增减；同一目录短时间大量变更会自动汇总为批量条目。动态记录持久化到 SQLite `activities` 表，仅保留最新 500 条，重启软件后仍可查看历史动态。
- **分类管理**：顶部「分类管理」可新建分类，并把指定文件或目录加入分类（同一分类内自动拒绝重复与任意祖先/后代嵌套）。子目录树、文件列表与检索结果列表均支持鼠标右键「加入分类…」；目录页操作栏、子目录树节点、文件行与检索结果行也提供「加入分类」图标按钮，点击后可选择已有分类，或直接输入名称新建分类并加入。分类只维护已加入的指定条目本身：详情不展开目录内部的子目录与文件列表，分类内检索仅在已加入的目录与文件条目中按名称/路径匹配；目录条目会展示占用大小，优先直接读取已监听检索目录的扫描缓存，未命中缓存时再兜底统计磁盘大小。左侧每个分类条目的最右侧提供刷新、重命名、删除三个图标按钮：刷新会选中该分类并重新读取其目录列表（同步最新缓存占用大小），重命名与删除直接作用于该行对应的分类（删除分类不会删除磁盘文件）；左侧分类列表与右侧详情面板高度随窗口自适应，各自内部滚动，无全局滚动条。右侧详情顶部统计行展示加入条目 / 目录 / 文件数量，并在最右侧提供「全部清理」按钮：确认后永久删除分类内目录条目的全部文件与子目录（保留目录本身），直接加入分类的文件会被删除并移出分类；磁盘根目录及与程序数据目录重叠的路径受保护不允许清理。需要重新扫描的已监听根目录会在清理后自动触发重扫以校准缓存。
- **本地优先**：所有索引、分类、动态与配置均在本地，无任何网络请求。SQLite 使用纯 Go 驱动 `modernc.org/sqlite`，无需 CGO。
- **资源管理器集成**：支持在资源管理器中打开目录或定位文件、用默认程序打开文件、复制当前路径。

## 技术栈

| 层 | 说明 |
| --- | --- |
| 桌面壳 | Wails v2.12.0（Windows WebView2），窗口 1320×840，最小 1080×680 |
| 后端 | Go 1.24，`internal/model`、`internal/store`、`internal/scanner`、`internal/engine` |
| 存储 | SQLite（WAL 模式），纯 Go 驱动 `modernc.org/sqlite v1.40.1` |
| 文件监听 | `github.com/fsnotify/fsnotify v1.9.0`，逐目录注册，事件防抖 + 脏目录对账 |
| 前端 | 纯静态 HTML + CSS + 原生 JS（`frontend/dist`，通过 `go:embed` 内嵌），无需 Node/npm |

## 目录结构

```
yourfilesearch/
├─ main.go                  Wails 入口，内嵌 frontend/dist
├─ app.go                   Wails 绑定方法（GetAppInfo / ListRoots / AddRoot / ...）
├─ datadir.go               数据目录解析（DB、日志、WebView 缓存）
├─ shell_windows.go         资源管理器定位 / 默认程序打开
├─ internal/
│  ├─ model/                前后端数据结构
│  ├─ store/                SQLite 读写、检索与增量更新
│  ├─ scanner/              递归扫描与大小汇总
│  └─ engine/               根目录管理、扫描调度、监听防抖、目录对账
├─ frontend/dist/           前端静态资源（index.html / style.css / app.js / assets）
├─ build/                   应用图标（appicon.png / appicon.svg）
├─ build.ps1                本地构建脚本（测试包 / 正式包）
├─ wails.json               Wails 工程配置
└─ VERSION                  版本号（0.0.1）
```

## 数据与统计口径

- **数据目录**：默认位于 exe 同级的 `data/`（不可写时回退到 `%APPDATA%\YourFileSearch\data`）；可通过环境变量 `YOURFILESEARCH_DATA_DIR` 指定。
  - 数据库：`yourfilesearch.db`
  - 运行日志：`app.log`
  - WebView 缓存：`data/webview`
- **目录大小**：每个目录的 `size` / `fileCount` / `dirCount` 均为**递归值**；`ownSize` / `directFiles` / `directDirs` 为当前目录的直接统计；子目录数不含自身，根目录的 `totalDirs` 包含根自身。
- **扫描**：首次添加后后台串行扫描（深度优先），扫描完成一次性写入快照并开始监听；启动时会对已有的根目录自动后台重扫以校准缓存。
- **监听与增量更新**：每个目录被扫描进入时先挂监听再读取内容，避免漏事件；事件进入脏目录队列，稳定约 280ms（最长等待约 1.2s）后对脏目录做差异对账，新增目录递归补扫并补挂监听，删除目录整棵清理，增量沿祖先链逐层更新到根。
- **变更动态存储**：监听产生的变更记录写入 SQLite `activities` 表，每次写入后在同一事务内裁剪，只保留最新的 500 条；读取时按写入顺序倒序返回，重启后历史记录不丢失。
- **分类存储与清理**：分类保存在 SQLite `categories` / `category_items` 表，分类条目仅保存路径引用；分类详情不展开目录内部列表，分类内检索也仅匹配已加入的目录/文件条目名称与路径；目录占用大小优先从已监听检索目录的 SQLite 缓存读取，未命中（如未添加为检索目录）时兜底遍历磁盘统计。`ClearCategory` 会清理目录条目内部内容，清理前校验保护路径（磁盘根目录、程序数据目录及其重叠路径），删除失败项会记录在结果 `failures` 中继续处理其它条目，目录条目本身保留并计入 `KeptDirs`。
- **根目录不可用**：若根目录被移走或离线，保留已有缓存并标记为「不可用」；恢复后重新扫描即可。

## 后端绑定接口（`window.go.main.App`）

`GetAppInfo()`、`ChooseDirectory()`、`ListRoots()`、`AddRoot(path)`、`RemoveRoot(id)`、`RescanRoot(id)`、`GetDirectory(rootId, path)`、`Search(req)`、`GetActivities(limit)`、`OpenInExplorer(path, selectItem)`、`OpenPath(path)`、`OpenDataDir()`、`ListCategories()`、`CreateCategory(name)`、`RenameCategory(id, name)`、`DeleteCategory(id)`、`ChooseCategoryDirectory()`、`ChooseCategoryFile()`、`AddCategoryItem(categoryId, path)`、`RemoveCategoryItem(categoryId, itemId)`、`GetCategoryDetail(categoryId)`、`ClearCategory(categoryId)`。

后端向前端推送的事件：`scan:state`、`roots:changed`、`tree:changed`、`activity:new`。

## 构建与运行

环境要求：

- Go 1.24+（本机位于 `D:\software\Go\bin`，脚本会自动探测）
- Wails CLI v2（可选，仅 `wails dev/build` 需要；本仓库主要用 `go build -tags desktop,production` 构建）
- `go-winres`（可选，用于写入 exe 图标与文件版本属性；本机位于 `%USERPROFILE%\go\bin\go-winres.exe`）
- Windows 10/11（WebView2 运行时）

构建命令：

```powershell
# 1. 先出测试包，交由人工验证
powershell -ExecutionPolicy Bypass -File .\build.ps1 -Test
# 产物：dist\文件检索工具-test-0.0.1.exe

# 2. 验证通过后出正式包
powershell -ExecutionPolicy Bypass -File .\build.ps1
# 产物：dist\文件检索工具-release-0.0.1.exe
```

脚本会读取根目录 `VERSION` 作为版本号（也可用 `-Version 0.0.1` 临时指定），并注入 `main.appVersion` 与 `main.buildTime`。

> 说明：`build.ps1` 构建过程只生成 exe，不会自动启动程序；运行验证由开发者本人执行。

测试：

```powershell
$env:Path = 'D:\software\Go\bin;' + $env:Path
$env:GOFLAGS = '-mod=mod'
$env:GOPROXY = 'https://goproxy.cn,direct'
go vet ./...
go test ./... -count=1
```

## 版本记录

- **0.0.1**：首个版本。完成目录添加/移除、逐层扫描与 SQLite 缓存、目录下钻浏览、缓存检索、fsnotify 递归监听与增量统计、实时变更动态、分类管理与全部清理、前端桌面界面与 0.0.1 构建脚本。