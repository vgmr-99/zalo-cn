# Zalo PC 26.12.x 汉化适配说明

本 fork 在原项目基础上适配了 Zalo PC 26.12.10（2026-12 实测）。适配了三处不兼容，让一键安装器在最新版上也能正常装、正常启动。

## 1. asar 完整性校验（核心改动，26.12.x 新增）

### 现象
装上汉化包后 Zalo 无法启动，控制台报：
```
FATAL:electron\shell\common\asar\asar_util.cc:224
Integrity check failed for asar archive entry '<header>'
(1f02c6b3... vs c20cc18b..., 3479461 bytes)
```

### 根因
Zalo.exe 开启了 Electron 的 `EnableEmbeddedAsarIntegrityValidation` fuse。
Windows 下期望的 header hash 以 64 位 hex 字符串嵌在 exe 的 `ElectronAsar` 资源里。
原脚本重打包 app.asar 后 header 变了，但 exe 里的期望值没变，Electron 启动时直接 FATAL 退出。

### 校验算法（实测确认）
```
header hash = SHA256(asar 文件 offset 16 起、JSON 解析器解析出的精确 JSON 字节)
```
注意 JSON 尾部有 `\x00` padding + `cons` 尾标，不能算进 hash。
用原版和汉化版两个包分别验证过，与 exe 里的期望值 / 报错中的实际值完全一致。

### 适配实现
`pc/work/auto_patch.py` 新增 `asar_header_hash()` 和 `patch_asar_integrity()`：
- 安装 asar 后，计算新包的 header hash
- 找到 exe 里唯一的 64hex 期望值，替换成新值
- 替换前备份 `Zalo.exe.bak.zalocn`（回退用）
- 老版本 exe 没有校验值 / exe 被占用时安全跳过，不影响主流程

## 2. 语言菜单标签改成 JS 转义写法（26.12.x 新增）

### 现象
打包成功但 `auto_patch.py` 校验报「新包汉化标记异常 中=0/越=0，拒绝替换」。

### 根因
26.12.x 把界面串 `Tiếng Việt` 改成了 JS 转义字面量 `Ti\u1ebfng Vi\u1ec7t`（字面反斜杠 u）。
`03_apply.py` 原来只认真实 Unicode 字符，12 处语言菜单标签没被换成「中文」。

### 适配实现
`pc/work/03_apply.py` 的 `LABEL_VARIANTS` 同时匹配真实 Unicode 和 JS 转义两种写法。

## 3. raw 目录错位（老版本遗留坑，新电脑必踩）

### 现象
`01_parse.py` 报 `ERROR: place the app's lang-en.*.js into zalopc/raw/ first`。

### 根因
脚本从未创建 `raw/` 目录，`shutil.copy2(chunk, RAW)` 把词库写成了一个名为 `raw` 的文件。

### 适配实现
`pc/work/auto_patch.py` 启动时统一确保 `RAW/extract/build_app/dist_v2` 是目录，
若发现同名文件自动改名 `.baked`。

## 附带修复
- `INSTALL_ROOT` / `04_pack.py` 不再写死作者路径 `C:/Users/laogu/...`，
  改为自动探测 `%LOCALAPPDATA%\Programs\Zalo`，支持环境变量 `ZALOPC_INSTALL_ROOT` 覆盖。

## 验证结果（2026-12-11 真机）
- Zalo PC 26.12.10，Windows，Node 22 / Python 3.10
- `auto_patch.py --check`：`汉化=True 翻译注入=True 标记(中=10/越=0)`
- 启动正常：8 个 Zalo.exe 进程 + ZaloAttest + ZaloCap，无 FATAL
- 新包 159MB，13200 文件，43 个原生 unpacked 文件字节级一致

## 回退
1. `resources/app.asar.bak.26.12.10_*` 复制回 `resources/app.asar`
2. `Zalo.exe.bak.zalocn` 复制回 `Zalo.exe`
3. （可选）`update_meta.json.bak` 复制回 `update_meta.json`

