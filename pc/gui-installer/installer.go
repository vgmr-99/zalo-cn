package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// findWorkDir 找 work 文件夹：优先 exe 旁，其次 LOCALAPPDATA
func findWorkDir() string {
	exe, err := os.Executable()
	if err == nil {
		d := filepath.Dir(exe)
		if fileExists(filepath.Join(d, "auto_patch.py")) && writable(d) {
			return d
		}
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		h, _ := os.UserHomeDir()
		local = filepath.Join(h, "AppData", "Local")
	}
	p := filepath.Join(local, "Zalocn", "work")
	if err := os.MkdirAll(p, 0755); err != nil {
		return ""
	}
	return p
}

// runInstall 执行完整汉化安装流程
func runInstall(logf func(string, string), progress func(int, string), daemon bool) error {
	progress(3, "检查环境")
	logf("准备安装环境…", "step")

	py := findPython()
	if py == "" {
		return fmt.Errorf("Python 3.8+ 未就绪，请点「一键补齐运行环境」")
	}
	node, npx := findNode()
	if npx == "" {
		return fmt.Errorf("Node.js/npx 未就绪，请点「一键补齐运行环境」")
	}
	// 绝对路径传给脚本，绕开 PATH 差异（免安装版不一定在 PATH 里）
	_ = os.Setenv("ZALOPC_NODE", node)
	inst, err := findZaloInstall()
	if err != nil {
		return err
	}
	logf("Zalo 版本："+inst.Version+"　目录："+inst.Root, "info")

	workDir := findWorkDir()
	if workDir == "" {
		return fmt.Errorf("%s", "无法创建工作目录，请以管理员身份运行或检查磁盘权限")
	}
	progress(8, "准备工程文件")
	logf("工程目录："+workDir, "info")
	if err := releasePayload(workDir); err != nil {
		return fmt.Errorf("写入工程文件失败：%v", err)
	}
	for _, d := range []string{"raw", "extract", "build_app", "dist_v2", "translate", "seed", "bing"} {
		p := filepath.Join(workDir, d)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		_ = os.MkdirAll(p, 0755)
	}
	if !writable(workDir) {
		return fmt.Errorf("工程目录不可写：%s", workDir)
	}
	logf("工程文件写入完成", "ok")

	progress(15, "安装汉化与翻译")
	logf("开始运行汉化安装脚本，日志如下：", "step")
	cmd := exec.Command(py, "auto_patch.py")
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(),
		"ZALOPC_INSTALL_ROOT="+inst.Root,
		"PYTHONIOENCODING=utf-8",
		"PYTHONUTF8=1",
	)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("无法捕获脚本输出：%v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("无法捕获脚本错误：%v", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动脚本失败：%v", err)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go streamLog(stdout, logf, &wg, 15, 88, progress)
	go streamLog(stderr, logf, &wg, 15, 88, progress)
	wg.Wait()

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("安装脚本执行失败：%v", err)
	}
	progress(92, "安装开机守护")
	if daemon {
		pyw := pythonwPath(py)
		if err := installDaemon(workDir, pyw, logf); err != nil {
			logf("开机守护安装失败（不影响汉化）："+err.Error(), "warn")
		} else {
			logf("开机守护已安装", "ok")
		}
	} else {
		_ = uninstallDaemon(logf)
		logf("已跳过/移除开机守护", "info")
	}
	progress(100, "完成")
	logf("全部完成，Zalo 已重启并带上汉化+翻译", "ok")
	return nil
}

func pythonwPath(py string) string {
	dir := filepath.Dir(py)
	p := filepath.Join(dir, "pythonw.exe")
	if fileExists(p) {
		return p
	}
	return py
}

func streamLog(r io.Reader, logf func(string, string), wg *sync.WaitGroup, pLo, pHi int, progress func(int, string)) {
	defer wg.Done()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	stepWeights := map[string]int{
		"1/7": 18, "2/7": 28, "3/7": 38, "4/7": 58,
		"5/7": 72, "6/7": 80, "7/7": 86,
	}
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			continue
		}
		typ := "info"
		step := ""
		for k, wt := range stepWeights {
			if strings.Contains(line, k) {
				pct := pLo + (pHi-pLo)*wt/100
				step = "步骤 " + k
				progress(pct, step)
				break
			}
		}
		lower := strings.ToLower(line)
		if strings.Contains(line, "ERROR") || strings.Contains(line, "失败") || strings.Contains(line, "FATAL") ||
			strings.Contains(lower, "traceback") {
			typ = "err"
		} else if strings.Contains(line, "完成") || strings.Contains(line, "已同步") || strings.Contains(line, "已替换") {
			typ = "ok"
		} else if strings.Contains(line, "警告") || strings.Contains(line, "WARN") {
			typ = "warn"
		}
		logf(line, typ)
	}
}

// installDaemon 在 Startup 建快捷方式，显式传 pythonw 与脚本路径，杜绝硬编码
func installDaemon(workDir, pyw string, logf func(string, string)) error {
	vbs := filepath.Join(workDir, "watch_zh.vbs")
	if !fileExists(vbs) {
		return fmt.Errorf("未找到 watch_zh.vbs")
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return fmt.Errorf("APPDATA 环境变量缺失")
	}
	startup := filepath.Join(appData, `Microsoft\Windows\Start Menu\Programs\Startup`)
	if err := os.MkdirAll(startup, 0755); err != nil {
		return err
	}
	lnk := filepath.Join(startup, "ZalocnWatch.lnk")
	args := fmt.Sprintf(`"%s" "%s"`, vbs, pyw)
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s'); `+
		`$s.TargetPath='wscript.exe'; $s.Arguments='%s'; $s.WorkingDirectory='%s'; `+
		`$s.Description='Zalo 汉化守护（更新后自动重打）'; $s.Save()`,
		escapePS(lnk), escapePS(args), escapePS(workDir))
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, tail(string(out), 300))
	}
	return nil
}

func uninstallDaemon(logf func(string, string)) error {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return nil
	}
	lnk := filepath.Join(appData, `Microsoft\Windows\Start Menu\Programs\Startup`, "ZalocnWatch.lnk")
	if !fileExists(lnk) {
		return nil
	}
	if err := os.Remove(lnk); err != nil {
		return err
	}
	logf("已移除开机守护快捷方式", "info")
	return nil
}

// runRollback 一键还原原版：按时间戳取最新备份，恢复 asar / exe / update_meta
func runRollback(logf func(string, string)) error {
	inst, err := findZaloInstall()
	if err != nil {
		return err
	}
	logf("目标目录：" + inst.Root, "info")

	// 1) app.asar 最新备份
	pattern := filepath.Join(inst.Resources, `app.asar.bak.*`)
	matches, _ := filepath.Glob(pattern)
	sort.Slice(matches, func(i, j int) bool {
		si, _ := os.Stat(matches[i])
		sj, _ := os.Stat(matches[j])
		if si == nil || sj == nil {
			return matches[i] < matches[j]
		}
		return si.ModTime().After(sj.ModTime())
	})
	if len(matches) == 0 {
		logf("未找到 app.asar 备份，跳过", "warn")
	} else {
		if err := copyFileAtomic(matches[0], filepath.Join(inst.Resources, "app.asar")); err != nil {
			return fmt.Errorf("还原 app.asar 失败：%v", err)
		}
		logf("已还原 app.asar ← "+filepath.Base(matches[0]), "ok")
	}

	// 2) Zalo.exe 完整性 hash 备份
	if inst.Exe != "" {
		bak := inst.Exe + ".bak.zalocn"
		if fileExists(bak) {
			if err := copyFileAtomic(bak, inst.Exe); err != nil {
				return fmt.Errorf("还原 Zalo.exe 失败：%v", err)
			}
			logf("已还原 Zalo.exe（恢复原版完整性校验）", "ok")
		} else {
			logf("未找到 Zalo.exe.bak.zalocn，跳过", "warn")
		}
	}

	// 3) update_meta.json
	metaDir := filepath.Dir(inst.Resources)
	metaBak := filepath.Join(metaDir, "update_meta.json.bak")
	if fileExists(metaBak) {
		if err := copyFileAtomic(metaBak, filepath.Join(metaDir, "update_meta.json")); err != nil {
			logf("还原 update_meta.json 失败："+err.Error(), "warn")
		} else {
			logf("已还原 update_meta.json", "ok")
		}
	}

	// 4) 移除开机守护
	_ = uninstallDaemon(logf)
	return nil
}

func copyFileAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".zalocn-restore"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// 保留给测试使用：列出候选版本目录
func listVersions(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	re := regexp.MustCompile(`(?i)^Zalo-(\d+)\.(\d+)\.(\d+)$`)
	var out []string
	for _, e := range entries {
		if e.IsDir() && re.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

var _ = time.Now
