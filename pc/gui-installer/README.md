# Zalo一键汉化（PC 端 GUI 安装器）

双击 `Zalo一键汉化.exe`，一个现代风格的窗口：自动检查环境、缺什么一键补齐，然后一键完成界面汉化 + 消息翻译。单文件，无需携带其它文件。

## 功能

- **单文件**：exe 内嵌 HTML 界面、图标资源和完整汉化工程（脚本 + 5.5MB 词库）
- **四格环境面板**：Python / Node.js / WebView2 / Zalo PC，一行四格对称显示
- **一键补齐运行环境**：面板右上角常驻按钮，缺几项显示几项，点击后按 Python → Node → WebView2 顺序静默下载安装，卡片实时刷新；单项也可单独安装
- **主按钮联动**：环境不全时主按钮变成「先补齐运行环境」，点击即补齐，不用到处找入口
- **Zalo 未安装**：卡片显示「去下载」，点开官网下载页（Zalo 没有静默安装包，只能引导）
- **一键汉化**：写工程文件 → 汉化 → 翻译注入 → 替换 asar → 同步 exe 完整性校验 → 重启 Zalo
- **实时日志 + 进度条**：黑底日志框实时回传脚本输出，带颜色区分，可一键复制
- **开机守护**：可勾选，Zalo 更新后自动重打补丁
- **整页无滚动条**：窗口锁高，滚动只发生在日志框内部

## 界面

卡片式布局、淡绿背景、SVG 图标、无 emoji。窗口 1000×720，顶部标题 + 四格环境卡 + 主操作区 + 自适应高度的日志区。

图标为上下双色结构：上半白底 + 从 `Zalo.exe` 原生图标抠出的蓝色 "Zalo" 字标，下半 Zalo 蓝底 + 白色「汉化」两字，外形沿用原生蓝色圆角方块。`extract_zalo_icon.py` 解析 PE 资源提取原生 ico（16→256 共 6 档），`make_icon.py` 合成多尺寸成品 ico 并输出尺寸对照图。

## 构建

需要 Go 1.24+（本机装在 `D:\ruanjian\kaifaHuanJing\go`）。

```bash
cd pc/gui-installer
bash build.sh
```

产物 `Zalo一键汉化.exe`（约 13MB，Windows x64，纯 Go 无 CGO）。

`build.sh` 先把 `pc/work` 的最新脚本与词库同步进 `payload/`，再编译；`rsrc.syso`（图标 + DPI manifest）已随仓库提供，缺失或 `zalo-hanhua.ico` 比它新时会自动调用 `make_icon.py` 和 `rsrc` 重新生成，避免改了图标却仍嵌旧图。

## 技术栈

- **Go** + `github.com/jchv/go-webview2`（纯 Go WebView2 绑定，无 CGO，不需要 gcc）
- **HTML/CSS/JS** 内嵌界面，Go 通过 Bind 暴露 `checkEnv` / `recheckEnv` / `installEnv` / `installEnvAll` / `openZaloPage` / `startInstall` / `copyLog`
- 耗时操作在 goroutine 里跑，用 `w.Dispatch` 回传日志与进度到 UI 线程；`Bind` 返回值是 Promise，JS 侧必须 `await`
- `refreshPath()` 把静默安装后的目录补进当前进程 PATH，否则「补齐环境 → 立即汉化」在同一进程里找不到 python/npx
- 静默安装：Python `exe /quiet`、Node `msiexec /qn`、WebView2 官方引导程序 `/silent`

## 验证

- `go test ./...`：环境检测、Zalo 版本探测、payload 释放均通过
- 真机启动：四项环境正确显示，界面无滚动条
- exe 内嵌资源校验：脚本、词库、翻译 JS、守护脚本全部在内
