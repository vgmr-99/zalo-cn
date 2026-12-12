# Zalo一键汉化 从零安装指南（Windows PC）

> 适用：一台全新的 Windows 电脑，只装了 Zalo PC，其它环境（Python、Node.js、WebView2）都没有，也能靠一个 exe 全程点完。
> 版本：v1.0.0　程序：`Zalo-Hanhua-PC-v1.0.0.exe`

## 一句话流程

下载 exe → 双击 → 有缺失就点「一键补齐运行环境」→ 点「一键安装汉化」→ 完成。

## 第 1 步：下载并校验

1. 打开 <https://github.com/vgmr-99/Zalo-cn-pc/releases/latest>
2. 下载 `Zalo-Hanhua-PC-v1.0.0.exe`（约 13 MB，Windows x64 单文件）。
3. 可选校验完整性 —— 在 PowerShell 里执行：

   ```powershell
   Get-FileHash .\Zalo-Hanhua-PC-v1.0.0.exe -Algorithm SHA256
   ```

   结果应与 Release 正文里标注的 SHA-256 一致。不一致就重新下载。

## 第 2 步：首次运行（可能被 SmartScreen 拦）

双击 exe。exe 没有代码签名，Windows 可能弹出蓝色提示「Windows 已保护你的电脑」：

- 点 **更多信息** → **仍要运行**。
- 若下载文件被标记为来自网络、右键属性里有「解除锁定」，勾选后确定再运行。

程序启动时做两件事，都不需要你操作：

1. **先检查 WebView2**（窗口自身的运行引擎）。没有就静默下载安装，装完才弹窗口。如果自动安装失败，会弹系统提示并打开微软官网下载页 —— 装好后重新双击 exe 即可。
2. 窗口出来后自动检测环境。窗口标题显示 `Zalo一键汉化 v1.0.0`；右上角「关于 v1.0.0」按钮可查看软件介绍，发现新版时会变色并在弹窗里提示。

> 窗口是 1000×720。日志只在黑框内部滚动，整页没有滚动条。

## 第 3 步：看懂环境四格

窗口第一区是四个卡片，状态只有三种：

| 状态 | 含义 | 你要做的 |
|---|---|---|
| 绿色「已就绪」 | 检测通过，卡片显示版本或路径 | 不用管 |
| 黄色「未检测到」 | 缺这一项，卡片有「安装」或「去下载」按钮 | 点按钮，或走第 4 步的一键补齐 |
| 蓝色「安装中」 | 正在静默下载安装 | 等待，不要重复点 |

四项分别是：

- **Python** —— 需要 3.8+，按 PATH、py 启动器、注册表、常见安装目录顺序找。Windows 商店的 `python.exe` 占位程序会被识别为无效并跳过。
- **Node.js** —— 需要 `npx`。用官方**免安装 zip 版**，解压到 `%LOCALAPPDATA%\Zalocn\tools\node-v22.14.0`，不写注册表、不改系统 PATH、**不需要管理员权限**，也不会和系统已装的 Node 冲突。
- **WebView2 界面引擎** —— 窗口本身依赖，缺失时第 2 步已自动装。
- **Zalo PC** —— 检测已安装的最高版本，显示版本号和路径。

## 第 4 步：一键补齐运行环境

只要四格里有黄色卡片（Zalo 除外）：

- 点第一区右上角的 **「一键补齐运行环境（n）」**（n 是缺失数量）。
- 程序按 Python → Node.js → WebView2 顺序静默下载安装，每张卡片实时刷新，日志里显示进度。
- 也可以只点某张黄色卡片上的「安装」单独装。

补完后卡片变绿。若某项显示「安装失败：xxx」，原因会保留在卡片上，同时写在日志里 —— 照着日志处理（常见是网络不通或公司代理拦截下载）。

**Zalo PC 没有静默安装包**，只能自己装：点 Zalo 卡片的「去下载」打开官网 <https://zalo.me/pc>，按普通软件方式装好，再回来点第一区的「重新检测」圆形箭头按钮。

### Zalo 装在自定义位置怎么办

程序会自动找这些位置：`%LOCALAPPDATA%\Programs\Zalo`、`Program Files\Zalo`、注册表登记的卸载位置/App Paths、开始菜单快捷方式指向的位置、正在运行的 Zalo 进程路径。

如果是绿色版或装在别的盘，第一区点 **「指定路径」**，选择「包含 `Zalo-版本号` 子文件夹的那一层」目录（例如 `D:\Software\Zalo` 这一层，不是 `Zalo-26.12.10` 那层）。选完会验证，成功则卡片变绿，路径记到 `%LOCALAPPDATA%\Zalocn\zalo-root.txt`，以后不用再选。

## 第 5 步：一键安装汉化

环境四格全绿后：

1. 勾选「安装开机守护（Zalo 更新后自动重打）」。建议保留：Zalo 以后自动更新会覆盖汉化，守护每 10 分钟检查一次并自动重打。不需要就取消勾选。
2. 点 **「一键安装汉化」**。环境没齐时这个按钮会变成「先补齐运行环境」，点它等价于第 4 步。
3. 等进度条走完（日志实时滚动）。程序会：写工程文件 → 汉化界面 → 注入翻译 → 替换 `app.asar` → 同步 `Zalo.exe` 完整性校验 → 自动重启 Zalo。

日志出现「全部完成」即成功。日志可点「复制日志」粘贴给他人排查。

### 安装前提醒

若磁盘空间不足、工作目录或 Zalo 目录不可写、Zalo 正在运行，窗口上方会出现黄色提醒条。看到「Zalo 目录不可写，请以管理员身份运行」时：关掉程序，右键 exe → 以管理员身份运行，再走一遍。**先保存好聊天内容**——替换文件前程序会等 Zalo 退出，最多等 30 分钟。

## 第 6 步：验证效果

- Zalo 重启后界面应为简体中文；设置 → 语言里可在「中文 / English」之间切换。
- 收到外语消息会自动在下方显示中文译文；输入框旁的「译」按钮可把中文翻成越南语填回输入框（不会自动发送）。
- Zalo 正常启动没有 FATAL 报错，说明 26.12.x 的完整性校验已同步通过。

## 第 7 步：还原原版（卸载汉化）

窗口第二区右上角点 **「还原原版」**，确认后程序会：

- 用最新备份还原 `resources\app.asar`；
- 还原 `Zalo.exe`（恢复原版完整性校验）；
- 还原 `update_meta.json`；
- 删除开机守护快捷方式。

然后手动重启 Zalo 即回到原版。若还原时提示找不到备份，按手动方式处理：

1. 把 `resources\app.asar.bak.26.12.10_*`（时间戳最新的那个）复制回 `resources\app.asar`
2. 把 `Zalo.exe.bak.zalocn` 复制回 `Zalo.exe`
3. 可选：把 `update_meta.json.bak` 复制回 `update_meta.json`

## 常见问题

| 现象 | 原因与处理 |
|---|---|
| 双击 exe 没有任何窗口 | WebView2 安装失败。看 `%LOCALAPPDATA%\Zalocn\gui-error.log`，或手动安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) 后重开 |
| 提示「Windows 已保护你的电脑」 | 未签名 exe，点「更多信息 → 仍要运行」 |
| Zalo 卡片一直黄色 | 用「指定路径」手动选；选的时候要选包含 `Zalo-版本号` 子目录的那一层 |
| 某项安装失败但原因看不清 | 卡片 detail 和日志里都有失败原因，通常是网络或代理；处理后点「重新检测」 |
| Node.js 报 `exit status 1603` |  MSI 安装方式才会踩这个 Windows Installer 错误。本版用免安装 zip，不会出现；遇到请确认下载的是本版 exe |
| 提示「新包翻译标记缺失，拒绝替换」 | 本版已从 JS 源文件动态读取翻译版本，不会出现此误判。如遇到，请重新下载最新版 exe 再点「一键安装汉化」 |
| 装完 Zalo 起不来、报 Integrity check failed | 完整性校验没同步，点「还原原版」后重跑安装 |
| 更新 Zalo 后汉化没了 | 没装开机守护。重新运行 exe 点「一键安装汉化」，并勾选守护 |
| 想让程序强制模拟缺环境（调试） | 命令行设 `ZALOGUI_FORCE_MISSING=python,node` 再运行 exe |
| 已有 Python/Node 但程序找不到 | 设环境变量 `ZALOPC_PYTHON`、`ZALOPC_NODE` 指向 `python.exe`、`node.exe` 绝对路径 |

关键文件位置：

- 工作目录（脚本与词库）：`%LOCALAPPDATA%\Zalocn\work`
- 启动崩溃日志：`%LOCALAPPDATA%\Zalocn\gui-error.log`
- 汉化运行日志：`%LOCALAPPDATA%\Zalocn\work\auto_patch.log`
- 守护日志：`%LOCALAPPDATA%\Zalocn\work\watchdog.log`
- 手动指定的 Zalo 路径：`%LOCALAPPDATA%\Zalocn\zalo-root.txt`

## 隐私与免责

- 翻译功能会把**待翻译的那条消息文本**发到第三方公开接口（默认 bilibili `index-translate`，失败回落到 MyMemory / Google gtx）。不想发送请关闭自动翻译。
- 安装器本身不上传聊天记录、不收集账号信息；翻译 API 密钥（如自配）只存本机 localStorage。
- 只改界面文字与显示层脚本，不碰登录、账号、加密和网络逻辑。
- 与 Zalo（VNG Corporation）无关，Zalo 名称与图标归原权利人所有。仅供个人学习研究。
