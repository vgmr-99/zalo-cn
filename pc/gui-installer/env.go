package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"archive/zip"
)

// EnvItem 前端环境卡片的数据
type EnvItem struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	State  string `json:"state"` // ok / missing / installing
	Detail string `json:"detail"`
}

type zaloInstall struct {
	Root       string // 传给 auto_patch.py 的 ZALOPC_INSTALL_ROOT
	Version    string // Zalo-26.12.10
	VersionDir string
	Resources  string
	Asar       string
	Exe        string // 版本目录里的主程序 Zalo.exe
	Launcher   string // Root 下的引导器 Zalo.exe（可能存在）
}

var envOrder = []string{"python", "node", "webview", "zalo"}
var zaloVerRe = regexp.MustCompile(`(?i)^Zalo-(\d+)\.(\d+)\.(\d+)$`)

func envName(key string) string {
	switch key {
	case "python":
		return "Python"
	case "node":
		return "Node.js"
	case "webview":
		return "WebView2 界面引擎"
	case "zalo":
		return "Zalo PC"
	}
	return key
}

// detectEnv 检测四项环境，返回给前端
func detectEnv() []EnvItem {
	forced := map[string]bool{}
	for _, k := range strings.Split(os.Getenv("ZALOGUI_FORCE_MISSING"), ",") {
		if k = strings.TrimSpace(k); k != "" {
			forced[k] = true
		}
	}
	out := make([]EnvItem, 0, 4)
	for _, key := range envOrder {
		item := EnvItem{Key: key, Name: envName(key)}
		ok, detail := checkOne(key)
		if forced[key] {
			item.State, item.Detail = "missing", "模拟缺失（调试）"
		} else if ok {
			item.State, item.Detail = "ok", detail
		} else {
			item.State, item.Detail = "missing", detail
		}
		out = append(out, item)
	}
	return out
}

func checkOne(key string) (bool, string) {
	switch key {
	case "python":
		if p := findPython(); p != "" {
			if v := pythonVersion(p); v != "" {
				return true, fmt.Sprintf("%s（%s）", v, shortPath(p))
			}
			return false, "Python 版本过低或无响应，需 3.8+"
		}
		return false, "未检测到，可一键安装"
	case "node":
		if _, npx := findNode(); npx != "" {
			return true, shortPath(npx)
		}
		return false, "未检测到，可一键安装"
	case "webview":
		return checkWebView2()
	case "zalo":
		if inst, err := findZaloInstall(); err == nil {
			label := inst.Version
			if label == "" {
				label = "便携版"
			}
			return true, label + "（" + shortPath(inst.Root) + "）"
		}
		return false, "未找到：可点「指定路径」手动选择安装目录"
	}
	return false, ""
}

func pythonVersion(p string) string {
	out := runCapture(p, "--version")
	if out == "" {
		return ""
	}
	s := strings.TrimSpace(out)
	re := regexp.MustCompile(`(\d+)\.(\d+)`)
	m := re.FindStringSubmatch(s)
	if len(m) >= 3 {
		maj, _ := strconv.Atoi(m[1])
		min, _ := strconv.Atoi(m[2])
		if maj < 3 || (maj == 3 && min < 8) {
			return ""
		}
	}
	return s
}

func shortPath(p string) string {
	if len(p) <= 46 {
		return p
	}
	return "…" + p[len(p)-43:]
}

func runCapture(cmd string, args ...string) string {
	out, err := exec.Command(cmd, args...).CombinedOutput()
	if err != nil {
		return ""
	}
	return string(out)
}

// findPython 找可用的 Python 3.8+：PATH -> py launcher -> 注册表 -> 常见目录。
// 用 --version 验证，避开 Windows 商店的 python.exe 存根。
func findPython() string {
	if env := strings.Trim(strings.TrimSpace(os.Getenv("ZALOPC_PYTHON")), `"`); env != "" {
		if fileExists(env) && pythonVersion(env) != "" {
			return env
		}
	}
	cands := []string{}
	for _, n := range []string{"python", "python3"} {
		if p, err := exec.LookPath(n); err == nil {
			cands = append(cands, p)
		}
	}
	if p, err := exec.LookPath("py"); err == nil {
		if out, err := exec.Command(p, "-3", "-c", "import sys; print(sys.executable)").Output(); err == nil {
			if q := strings.TrimSpace(string(out)); fileExists(q) {
				cands = append(cands, q)
			}
		}
	}
	for _, base := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if base == "" {
			continue
		}
		for _, root := range []string{filepath.Join(base, "Programs", "Python"), filepath.Join(base, "Python")} {
			entries, err := os.ReadDir(root)
			if err != nil {
				continue
			}
			for _, e := range entries {
				if !e.IsDir() || !strings.HasPrefix(strings.ToLower(e.Name()), "python3") {
					continue
				}
				cands = append(cands, filepath.Join(root, e.Name(), "python.exe"))
			}
		}
	}
	for i := 13; i >= 8; i-- {
		cands = append(cands, fmt.Sprintf(`C:\Python3%d\python.exe`, i))
	}
	for _, hive := range []string{"HKLM", "HKCU"} {
		for _, sub := range regQueryValues(hive + `\SOFTWARE\Python\PythonCore`) {
			v := strings.Trim(regQueryOne(sub+`\InstallPath`, "ExecutablePath"), `"`)
			if v != "" {
				cands = append(cands, v)
			}
		}
	}
	for _, p := range cands {
		if fileExists(p) && pythonVersion(p) != "" {
			return p
		}
	}
	return ""
}

// findNode 返回 (node.exe, npx.cmd)
func findNode() (string, string) {
	if env := strings.Trim(strings.TrimSpace(os.Getenv("ZALOPC_NODE")), `"`); env != "" {
		if fileExists(env) {
			return env, filepath.Join(filepath.Dir(env), "npx.cmd")
		}
	}
	node, _ := exec.LookPath("node")
	npx, _ := exec.LookPath("npx")
	if node != "" && npx != "" {
		return node, npx
	}
	cands := []string{}
	// 免安装版优先：GUI 把 zip 解压到这里，不依赖 MSI，也不会因组策略失败
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		toolRoot := filepath.Join(local, "Zalocn", "tools")
		if entries, err := os.ReadDir(toolRoot); err == nil {
			for _, e := range entries {
				if e.IsDir() && strings.HasPrefix(strings.ToLower(e.Name()), "node-") {
					cands = append(cands, filepath.Join(toolRoot, e.Name(), "node.exe"))
				}
			}
		}
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		cands = append(cands, filepath.Join(base, "nodejs", "node.exe"),
			filepath.Join(base, "Programs", "nodejs", "node.exe"))
	}
	for _, root := range regQueryValues(`HKLM\SOFTWARE\Node.js`) {
		cands = append(cands, filepath.Join(root, "node.exe"))
	}
	for _, p := range cands {
		if fileExists(p) {
			q := filepath.Join(filepath.Dir(p), "npx.cmd")
			if fileExists(q) {
				return p, q
			}
		}
	}
	return "", ""
}

func checkWebView2() (bool, string) {
	paths := []string{
		`HKLM\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`,
		`HKLM\SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`,
		`HKCU\SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`,
	}
	for _, p := range paths {
		out, err := exec.Command("reg", "query", p, "/v", "pv").CombinedOutput()
		if err == nil && strings.Contains(string(out), "REG_SZ") {
			re := regexp.MustCompile(`REG_SZ\s+([\d.]+)`)
			m := re.FindStringSubmatch(string(out))
			if len(m) >= 2 {
				return true, "Runtime " + m[1]
			}
			return true, "已安装"
		}
	}
	// 固定版本运行时
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if base == "" {
			continue
		}
		root := filepath.Join(base, "Microsoft", "EdgeWebView", "Application")
		entries, err := os.ReadDir(root)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() && fileExists(filepath.Join(root, e.Name(), "WebView2Loader.dll")) {
					return true, "固定版 Runtime " + e.Name()
				}
			}
		}
	}
	return false, "未检测到，可一键安装"
}

// findZaloInstall 全面探测 Zalo 安装位置。
// 快速路径：环境变量 -> LOCALAPPDATA -> Program Files；
// 慢速路径：注册表卸载项/App Paths -> 开始菜单快捷方式 -> 运行进程。
func findZaloInstall() (zaloInstall, error) {
	seen := map[string]bool{}
	var roots []string
	add := func(p string) {
		p = strings.Trim(strings.TrimSpace(p), `"`)
		if p == "" {
			return
		}
		p = filepath.Clean(p)
		if !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			roots = append(roots, p)
		}
	}

	if env := os.Getenv("ZALOPC_INSTALL_ROOT"); env != "" {
		add(env)
		add(filepath.Dir(env))
	}
	if f := loadZaloRootOverride(); f != "" {
		add(f)
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		h, _ := os.UserHomeDir()
		local = filepath.Join(h, "AppData", "Local")
	}
	add(filepath.Join(local, "Programs", "Zalo"))
	for _, pf := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if pf != "" {
			add(filepath.Join(pf, "Zalo"))
			add(filepath.Join(pf, "Zalo PC"))
		}
	}

	best, found := pickBestZalo(roots)
	if found {
		return best, nil
	}

	// 注册表：卸载项 InstallLocation / DisplayIcon / App Paths
	for _, hive := range []string{"HKLM", "HKCU"} {
		for _, suffix := range []string{
			`SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
			`SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
		} {
			for _, sub := range regQueryValues(hive + `\` + suffix) {
				disp := strings.ToLower(regQueryOne(sub, "DisplayName"))
				if !strings.Contains(disp, "zalo") {
					continue
				}
				add(regQueryOne(sub, "InstallLocation"))
				if icon := regQueryOne(sub, "DisplayIcon"); icon != "" {
					add(filepath.Dir(icon))
				}
			}
		}
		icon := regQueryOne(hive+`\SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\Zalo.exe`, "")
		if icon != "" {
			add(filepath.Dir(icon))
			add(filepath.Dir(filepath.Dir(icon)))
		}
	}
	best, found = pickBestZalo(roots)
	if found {
		return best, nil
	}

	// 开始菜单快捷方式
	for _, sm := range startMenuDirs() {
		entries, err := os.ReadDir(sm)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !strings.HasSuffix(strings.ToLower(e.Name()), ".lnk") || !strings.Contains(strings.ToLower(e.Name()), "zalo") {
				continue
			}
			if target := lnkTarget(filepath.Join(sm, e.Name())); target != "" {
				add(filepath.Dir(target))
				add(filepath.Dir(filepath.Dir(target)))
			}
		}
	}
	best, found = pickBestZalo(roots)
	if found {
		return best, nil
	}

	// 正在运行的进程
	for _, p := range runningZaloPaths() {
		add(filepath.Dir(p))
		add(filepath.Dir(filepath.Dir(p)))
	}
	best, found = pickBestZalo(roots)
	if found {
		return best, nil
	}
	return zaloInstall{}, fmt.Errorf("未找到 Zalo，请点「指定路径」选择安装目录")
}

func pickBestZalo(roots []string) (zaloInstall, bool) {
	var best zaloInstall
	found := false
	for _, root := range roots {
		inst, ok := probeZaloRoot(root)
		if !ok {
			continue
		}
		if !found || zaloGreater(inst.Version, best.Version) {
			best, found = inst, true
		}
	}
	return best, found
}

func probeZaloRoot(root string) (zaloInstall, bool) {
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return zaloInstall{}, false
	}
	if m := zaloVerRe.FindStringSubmatch(filepath.Base(root)); m != nil {
		return makeZaloInstall(filepath.Dir(root), filepath.Base(root))
	}
	if fileExists(filepath.Join(root, "resources", "app.asar")) {
		return makeZaloInstall(root, "")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return zaloInstall{}, false
	}
	for _, e := range entries {
		if e.IsDir() && zaloVerRe.MatchString(e.Name()) {
			return makeZaloInstall(root, e.Name())
		}
	}
	return zaloInstall{}, false
}

func makeZaloInstall(root, version string) (zaloInstall, bool) {
	dir := root
	if version != "" {
		dir = filepath.Join(root, version)
	}
	res := filepath.Join(dir, "resources")
	asar := filepath.Join(res, "app.asar")
	if !fileExists(asar) {
		return zaloInstall{}, false
	}
	exe := filepath.Join(dir, "Zalo.exe")
	if !fileExists(exe) {
		exe = ""
	}
	launcher := filepath.Join(root, "Zalo.exe")
	if !fileExists(launcher) {
		launcher = ""
	}
	if exe == "" && launcher == "" {
		return zaloInstall{}, false
	}
	return zaloInstall{Root: root, Version: version, VersionDir: dir, Resources: res, Asar: asar, Exe: exe, Launcher: launcher}, true
}

func zaloGreater(a, b string) bool {
	pa, pb := parseVer(a), parseVer(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parseVer(s string) [3]int {
	var out [3]int
	m := zaloVerRe.FindStringSubmatch(s)
	if m == nil {
		return out
	}
	for i := 0; i < 3; i++ {
		out[i], _ = strconv.Atoi(m[i+1])
	}
	return out
}

// findZaloRoot 兼容旧调用
func findZaloRoot() (string, string) {
	inst, err := findZaloInstall()
	if err != nil {
		return "", ""
	}
	return inst.Root, inst.Version
}

func regQueryValues(path string) []string {
	out, err := exec.Command("reg", "query", path, "/s").CombinedOutput()
	if err != nil {
		return nil
	}
	var res []string
	for _, line := range strings.Split(string(out), "\r\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "HKEY_") {
			res = append(res, line)
		}
	}
	return res
}

func regQueryOne(path, name string) string {
	args := []string{"query", path, "/v", name}
	if name == "" {
		args = []string{"query", path, "/ve"}
	}
	out, err := exec.Command("reg", args...).CombinedOutput()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\r\n") {
		idx := strings.Index(line, "REG_")
		if idx < 0 {
			continue
		}
		parts := strings.Fields(line[idx:])
		if len(parts) >= 2 {
			return strings.Join(parts[1:], " ")
		}
	}
	return ""
}

func startMenuDirs() []string {
	var out []string
	if appData := os.Getenv("APPDATA"); appData != "" {
		out = append(out, filepath.Join(appData, `Microsoft\Windows\Start Menu\Programs`))
	}
	if pd := os.Getenv("PROGRAMDATA"); pd != "" {
		out = append(out, filepath.Join(pd, `Microsoft\Windows\Start Menu\Programs`))
	}
	return out
}

func lnkTarget(path string) string {
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s'); $s.TargetPath`, escapePS(path))
	out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func runningZaloPaths() []string {
	ps := `Get-Process -Name Zalo -ErrorAction SilentlyContinue | ForEach-Object { $_.Path }`
	out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
	if err != nil {
		return nil
	}
	var res []string
	for _, line := range strings.Split(string(out), "\r\n") {
		if p := strings.TrimSpace(line); fileExists(p) {
			res = append(res, p)
		}
	}
	return res
}

func loadZaloRootOverride() string {
	b, err := os.ReadFile(zaloRootFile())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func saveZaloRootOverride(root string) error {
	p := zaloRootFile()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(root), 0644)
}

func zaloRootFile() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		h, _ := os.UserHomeDir()
		local = filepath.Join(h, "AppData", "Local")
	}
	return filepath.Join(local, "Zalocn", "zalo-root.txt")
}

// preflight 返回需要提醒用户的风险项
func preflight() []string {
	var warns []string
	if freeMB(os.TempDir()) < 300 {
		warns = append(warns, "系统盘可用空间不足 300MB，汉化包约需 200MB")
	}
	work := filepath.Join(os.Getenv("LOCALAPPDATA"), "Zalocn", "work")
	if err := os.MkdirAll(work, 0755); err != nil {
		warns = append(warns, "无法创建工作目录 "+work+"：请检查权限")
	} else if !writable(work) {
		warns = append(warns, "工作目录不可写："+work)
	}
	if inst, err := findZaloInstall(); err == nil {
		if freeMB(inst.Resources) < 500 {
			warns = append(warns, "Zalo 所在磁盘可用空间不足 500MB")
		}
		if !writable(inst.Resources) {
			warns = append(warns, "Zalo 目录不可写，请以管理员身份运行本程序")
		}
	}
	if runningZaloCount() > 0 {
		warns = append(warns, "检测到 Zalo 正在运行；安装时会等待它退出（最长 30 分钟），请先保存聊天内容")
	}
	return warns
}

func runningZaloCount() int {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq Zalo.exe", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return 0
	}
	return strings.Count(string(out), "Zalo.exe")
}

func freeMB(path string) int64 {
	ps := fmt.Sprintf(`[math]::Round((Get-PSDrive -PSProvider FileSystem '%s').Free/1MB)`, driveLetter(path))
	out, err := exec.Command("powershell", "-NoProfile", "-Command", ps).Output()
	if err != nil {
		return 1024
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return 1024
	}
	return v
}

func driveLetter(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil || len(abs) < 2 {
		return "C"
	}
	return strings.ToUpper(abs[:1])
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, "zalocn-wr-*")
	if err != nil {
		return false
	}
	p := f.Name()
	_ = f.Close()
	_ = os.Remove(p)
	return true
}

func downloadFile(url, dst string, progress func(int)) error {
	client := &http.Client{Timeout: 30 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 128*1024)
	lastPct := -1
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if total > 0 && progress != nil {
				pct := int(written * 100 / total)
				if pct != lastPct {
					lastPct = pct
					progress(pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	return nil
}

func installDependency(key string, logf func(string, string)) error {
	switch key {
	case "python":
		return installPython(logf)
	case "node":
		return installNode(logf)
	case "webview":
		return installWebView2(logf)
	default:
		return fmt.Errorf("该环境项无法自动安装：%s", key)
	}
}

func installPython(logf func(string, string)) error {
	const url = "https://www.python.org/ftp/python/3.12.10/python-3.12.10-amd64.exe"
	tmp := filepath.Join(os.TempDir(), "zalocn-python-3.12.10-amd64.exe")
	logf("正在下载 Python 3.12.10（约 27MB）…", "info")
	if err := downloadFile(url, tmp, func(pct int) {
		if pct%20 == 0 {
			logf(fmt.Sprintf("  下载进度 %d%%", pct), "info")
		}
	}); err != nil {
		return fmt.Errorf("下载失败：%v", err)
	}
	defer os.Remove(tmp)
	logf("正在静默安装 Python（自动加入 PATH）…", "info")
	cmd := exec.Command(tmp, "/quiet", "InstallAllUsers=0", "PrependPath=1", "Include_pip=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("安装失败：%v\n%s", err, tail(string(out), 500))
	}
	logf("Python 安装完成", "ok")
	return nil
}

// installNode 用官方免安装 zip 版，彻底绕开 MSI。
// 原因：msiexec 在别人机器上常因系统残留/组策略/Installer 服务返回 exit 1603，
// 改参数救不回来。zip 解压到用户私有目录，不写注册表、不需要管理员、不影响系统 Node。
func installNode(logf func(string, string)) error {
	const version = "v22.14.0"
	const url = "https://nodejs.org/dist/" + version + "/node-" + version + "-win-x64.zip"
	tmp := filepath.Join(os.TempDir(), "zalocn-node-"+version+"-win-x64.zip")
	logf("正在下载 Node.js 22 LTS 免安装版（约 30MB）…", "info")
	if err := downloadFile(url, tmp, func(pct int) {
		if pct%20 == 0 {
			logf(fmt.Sprintf("  下载进度 %d%%", pct), "info")
		}
	}); err != nil {
		return fmt.Errorf("下载失败：%v", err)
	}
	defer os.Remove(tmp)

	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		h, _ := os.UserHomeDir()
		local = filepath.Join(h, "AppData", "Local")
	}
	dst := filepath.Join(local, "Zalocn", "tools", "node-"+version)
	logf("正在解压到 "+dst+" …", "info")
	if err := unzipNode(tmp, dst); err != nil {
		return fmt.Errorf("解压失败：%v", err)
	}
	node := filepath.Join(dst, "node.exe")
	npx := filepath.Join(dst, "npx.cmd")
	if !fileExists(node) || !fileExists(npx) {
		return fmt.Errorf("解压后缺少 node.exe/npx.cmd")
	}
	// 立刻让当前进程能用：findNode 会命中这个目录
	_ = os.Setenv("ZALOPC_NODE", node)
	logf("Node.js 免安装版就绪："+dst, "ok")
	return nil
}

// unzipNode 解压 zip，剥掉顶层目录（node-v22.14.0-win-x64/...），并防目录穿越
func unzipNode(src, dst string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}
	for _, f := range r.File {
		// 跳过顶层目录，把 node-v22.14.0-win-x64/bin 的内容放到 dst 根
		parts := strings.Split(strings.ReplaceAll(f.Name, `\`, "/"), "/")
		if len(parts) < 2 {
			continue
		}
		rel := strings.Join(parts[1:], "/")
		if rel == "" || strings.Contains(rel, "..") {
			continue
		}
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, werr := io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if werr != nil {
			return werr
		}
	}
	return nil
}

func installWebView2(logf func(string, string)) error {
	const url = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
	tmp := filepath.Join(os.TempDir(), "zalocn-webview2-bootstrap.exe")
	logf("正在下载 WebView2 运行时引导程序（约 2MB）…", "info")
	if err := downloadFile(url, tmp, nil); err != nil {
		return fmt.Errorf("下载失败：%v", err)
	}
	defer os.Remove(tmp)
	logf("正在静默安装 WebView2 运行时…", "info")
	cmd := exec.Command(tmp, "/silent", "/install")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("安装失败：%v\n%s", err, tail(string(out), 500))
	}
	logf("WebView2 安装完成", "ok")
	return nil
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// refreshPath 把静默安装后新出现的目录补进当前进程 PATH
func refreshPath() {
	cands := []string{}
	for _, base := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if base == "" {
			continue
		}
		for _, p := range []string{
			filepath.Join(base, "Programs", "Python", "Python313"),
			filepath.Join(base, "Programs", "Python", "Python312"),
			filepath.Join(base, "Programs", "Python", "Python311"),
			filepath.Join(base, "Programs", "Python", "Python310"),
			filepath.Join(base, "Python313"), filepath.Join(base, "Python312"),
			filepath.Join(base, "nodejs"), filepath.Join(base, "Programs", "nodejs"),
		} {
			cands = append(cands, p)
		}
	}
	cands = append(cands, `C:\Program Files\nodejs`, `C:\Program Files (x86)\nodejs`)
	parts := strings.Split(os.Getenv("PATH"), ";")
	seen := make(map[string]bool, len(parts))
	for _, p := range parts {
		seen[strings.ToLower(strings.TrimSpace(p))] = true
	}
	added := false
	for _, c := range cands {
		key := strings.ToLower(c)
		if seen[key] || !dirExists(c) {
			continue
		}
		if !fileExists(filepath.Join(c, "python.exe")) &&
			!fileExists(filepath.Join(c, "node.exe")) &&
			!fileExists(filepath.Join(c, "npx.cmd")) {
			continue
		}
		parts = append(parts, c)
		seen[key] = true
		added = true
	}
	if added {
		_ = os.Setenv("PATH", strings.Join(parts, ";"))
	}
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func escapePS(s string) string {
	return strings.NewReplacer(`'`, `''`).Replace(s)
}
