# Zalo一键汉化（Windows PC 端）

> 面向 Zalo PC 26.12.x 的单文件可视化汉化安装器：自动检查环境、缺什么一键补齐、一键完成界面汉化与聊天翻译注入。

**当前版本 v1.0.0** · 下载：[Releases](https://github.com/vgmr-99/Zalo-cn-pc/releases/latest) → `Zalo-Hanhua-PC-v1.0.0.exe`（约 13 MB，Windows x64；下载后可自行改成中文名）

完整的从零安装步骤见 [INSTALL.md](INSTALL.md)。

本仓库只维护 **PC 端**。

## 功能

- **单文件**：exe 内嵌 HTML 界面、图标和完整汉化工程（脚本 + 5.5 MB 词库），不依赖其它文件
- **环境自检**：Python / Node.js / WebView2 / Zalo PC 四格面板，缺失项高亮
- **一键补齐运行环境**：常驻按钮，按 Python → Node.js → WebView2 顺序静默下载安装；单项也可单独安装，装完自动刷新 PATH
- **Zalo 未安装**：卡片给出「去下载」入口（Zalo 无静默安装包，只能引导到官网）
- **从零适配不同电脑**：自动探测 Zalo 安装目录（LOCALAPPDATA / Program Files / 注册表卸载项 / 开始菜单快捷方式 / 运行进程），自定义盘符或绿色版可点「指定路径」手动选择；Python/Node/WebView2 也按 PATH、注册表、常见目录逐一探测
- **安装前预检**：磁盘空间、工作目录与 Zalo 目录可写性、Zalo 是否正在运行，都会提前提示
- **一键汉化**：写工程文件 → 汉化 → 翻译注入 → 替换 `app.asar` → 同步 `Zalo.exe` 完整性校验 → 重启 Zalo
- **实时日志 + 进度条**：脚本输出实时回传窗口，可一键复制
- **开机守护**（可勾选）：Zalo 更新后自动重打补丁，翻译注入一起恢复；守护脚本路径与 Python 路径在运行时传入，不绑定任何机器
- **一键还原原版**：恢复 `app.asar` / `Zalo.exe` / `update_meta.json` 备份并移除开机守护
- **版本自检**：启动时静默检查 GitHub Release，发现新版时在标题栏提示
- 窗口 1000×720，卡片式布局、淡绿背景、SVG 图标，整页无滚动条

## 使用

1. 从 [Releases](https://github.com/vgmr-99/Zalo-cn-pc/releases/latest) 下载 exe，双击运行。详细步骤见 [INSTALL.md](INSTALL.md)。
2. 看四格环境面板。有缺失就点「一键补齐运行环境」（或单项「安装」），环境不全时主按钮本身也会变成「先补齐运行环境」。
3. 环境齐全后点「一键安装汉化」，等日志跑完，Zalo 会自动重启。

安装前自动备份，出问题可直接点窗口里的「还原原版」，或按下面「回退」手动还原。

### 首次运行被 SmartScreen 拦截

exe 未做 Authenticode 代码签名，Windows 可能提示「Windows 已保护你的电脑」。点「更多信息」→「仍要运行」即可。可对照 Release 正文里的 SHA-256 校验文件完整性。要彻底消除提示只能申请代码签名证书（Android 的 jks 不能用于 exe）。

### 隐私说明

翻译功能默认把**待翻译的那条消息文本**发送到第三方公开接口（bilibili `index-translate`），失败时回落到 MyMemory / Google gtx；安装器本身不联网上传聊天记录，也不会收集账号信息。配置里可改成自己的 OpenAI 兼容 API 地址与密钥（存在本机 localStorage）。不想发送任何消息请关闭自动翻译。

## 适配范围与技术要点

- **Zalo PC 26.12.10 实测通过**。26.12.x 新增了 asar 完整性校验，直接替换 `app.asar` 会报 `Integrity check failed for asar archive entry '<header>'` 导致 Zalo 起不来；本工具在替换后同步改写 `Zalo.exe` 里 `ElectronAsar` 资源中的 header SHA256（备份 `Zalo.exe.bak.zalocn`）。
- 兼容语言菜单的 `\uXXXX` / `\xNN` JS 转义写法，修复 `Chxe0o`、`dxf9ng vxe0` 一类乱码；修复后 `lang_vi` 与 `zh_dict` 乱码 795→0，替换数 5521→6453。
- 自动探测 `%LOCALAPPDATA%\Programs\Zalo`，不写死安装路径；可用 `ZALOPC_INSTALL_ROOT` 覆盖。
- 设置 → 语言可在 **中文 / English** 间切换；翻译引擎顺序为 **bilibili index-translate（免密钥）→ MyMemory → Google gtx**，每步校验译文，失败自动兜底。
- 只改界面文字与显示层脚本，**不碰登录、账号、加密与网络逻辑**；打包时校验原生模块字节级一致。

细节见 [pc/ZALO_26_12_ADAPTATION.md](pc/ZALO_26_12_ADAPTATION.md) 与 [pc/README.md](pc/README.md)。

## 回退

1. `resources/app.asar.bak.26.12.10_*` 复制回 `resources/app.asar`
2. `Zalo.exe.bak.zalocn` 复制回 `Zalo.exe`
3. （可选）`update_meta.json.bak` 复制回 `update_meta.json`

翻译注入单独回退：`pc/work/translate/restore-translate.ps1`。

## 目录结构

```
pc/gui-installer/          GUI 安装器源码（Go + 内嵌 HTML）与图标、构建脚本
pc/gui-installer/payload/  内嵌到 exe 的完整汉化工程
pc/work/                   汉化工具链主副本（01_parse → 02_translate → 03_apply → 04_pack）
pc/installer/              旧版命令行安装器
pc/ZALO_26_12_ADAPTATION.md  26.12.x 校验适配记录
pc/PC_STATE.md             历史状态与版本记录
```

## 从源码构建

需要 Go 1.24+（纯 Go，无 CGO，不需要 gcc）。`build.sh` 会自动在 PATH 和常见安装位置找工具，也可用 `GO_EXE` / `PY_EXE` / `RSRC_EXE` 显式指定：

```bash
cd pc/gui-installer
bash build.sh
```

`build.sh` 会先把 `pc/work` 的最新脚本与词库同步进 `payload/`，必要时重嵌图标资源，再产出 `Zalo一键汉化.exe`。exe 不入库，正式版本通过 Releases 分发。

验证：`go test ./...`（环境检测、从零构造的 Zalo 目录探测、用户缓存保留、版本比较、payload 释放）。GitHub Actions 在每次 push/PR 自动跑测试并构建 exe；打 `v*` tag 会自动发布 Release 并上传资产。

## 说明

MIT 协议。与 Zalo（VNG Corporation）无关，Zalo 名称与图标归原权利人所有；本工具仅供个人学习研究，公开分发请注意商标风险。
