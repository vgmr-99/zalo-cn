package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

const appVersion = "1.0.0"

var w webview.WebView

func main() {
	// -H windowsgui 下 stderr 不可见，启动期错误全部写文件
	defer func() {
		if r := recover(); r != nil {
			guiLog(fmt.Sprintf("panic: %v\n%s", r, debug.Stack()))
			messageBox("启动失败，详情见 %LOCALAPPDATA%\\Zalocn\\gui-error.log", "Zalo一键汉化")
		}
	}()

	refreshPath()

	// WebView2 是窗口本身的依赖：没有它窗口起不来，必须在 webview.New 之前处理
	if ok, _ := checkWebView2(); !ok {
		guiLog("WebView2 缺失，尝试静默安装…")
		noUI := func(s, t string) { guiLog(s) }
		if err := installWebView2(noUI); err != nil {
			guiLog("WebView2 安装失败：" + err.Error())
			messageBox("本程序界面需要 WebView2 运行时，自动安装失败。\n请联网后重试，或到微软官网下载安装 WebView2 Runtime。", "Zalo一键汉化")
			openURL("https://developer.microsoft.com/microsoft-edge/webview2/")
			return
		}
		if ok, _ := checkWebView2(); !ok {
			guiLog("WebView2 安装后仍检测不到")
			messageBox("WebView2 已安装但当前账户暂时检测不到，请重启电脑后重试。", "Zalo一键汉化")
			return
		}
	}

	w = webview.New(false)
	defer w.Destroy()
	w.SetTitle("Zalo一键汉化 v" + appVersion)
	w.SetSize(1000, 720, 0)
	bindAll()
	w.Navigate("data:text/html;charset=utf-8," + urlEncode(uiHTML))
	w.Run()
}

func guiLogPath() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		h, _ := os.UserHomeDir()
		local = filepath.Join(h, "AppData", "Local")
	}
	d := filepath.Join(local, "Zalocn")
	_ = os.MkdirAll(d, 0755)
	return filepath.Join(d, "gui-error.log")
}

func guiLog(s string) {
	f, err := os.OpenFile(guiLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), s)
}

func messageBox(text, caption string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	mb := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(caption)
	mb.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x40)
}

func openURL(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// urlEncode 把 HTML 转成 data URL 安全的百分号编码
func urlEncode(s string) string {
	const hex = "0123456789ABCDEF"
	out := make([]byte, 0, len(s)*3)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' || c == '/' || c == ':' {
			out = append(out, c)
		} else {
			out = append(out, '%', hex[c>>4], hex[c&0xf])
		}
	}
	return string(out)
}

func uiEval(js string) { w.Dispatch(func() { w.Eval(js) }) }

func uiLog(text, typ string) {
	uiEval(fmt.Sprintf("window.uiLog(%s, %s);", jsQuote(text), jsQuote(typ)))
}

func uiEnvUpdate(key, state, detail string) {
	uiEval(fmt.Sprintf("window.uiEnvUpdate(%s, %s, %s);", jsQuote(key), jsQuote(state), jsQuote(detail)))
}

func uiEnvFinished() {
	b, _ := json.Marshal(detectEnv())
	uiEval(fmt.Sprintf("window.uiEnvFinished(%s);", jsQuote(string(b))))
}

// finishEnvWithErrors 重拉环境快照，但保留每个失败项的真实原因，避免被 UI 全量刷新吞掉
func finishEnvWithErrors(errs map[string]string) {
	items := detectEnv()
	for i := range items {
		if msg, ok := errs[items[i].Key]; ok {
			items[i].State = "missing"
			items[i].Detail = msg
		}
	}
	b, _ := json.Marshal(items)
	uiEval(fmt.Sprintf("window.uiEnvFinished(%s);", jsQuote(string(b))))
}

func envSnapshot() string {
	b, _ := json.Marshal(detectEnv())
	return string(b)
}

func bindAll() {
	w.Bind("appVersion", func() string { return appVersion })

	w.Bind("checkEnv", func() string {
		refreshPath()
		return envSnapshot()
	})
	w.Bind("recheckEnv", func() string {
		refreshPath()
		return envSnapshot()
	})
	w.Bind("preflight", func() string {
		warns := preflight()
		if len(warns) == 0 {
			// JSON null 会让前端 JSON.parse 得到 null，读 .length 直接崩
			return "[]"
		}
		b, _ := json.Marshal(warns)
		return string(b)
	})
	w.Bind("installEnv", func(key string) {
		go func() {
			uiEnvUpdate(key, "installing", "正在安装…")
			if err := installDependency(key, uiLog); err != nil {
				uiLog("安装失败："+err.Error(), "err")
				finishEnvWithErrors(map[string]string{key: "安装失败：" + err.Error()})
				return
			}
			refreshPath()
			if ok, detail := checkOne(key); ok {
				uiEnvUpdate(key, "ok", detail)
			} else {
				uiLog(envName(key)+" 已安装但当前进程检测不到，建议重启本程序", "warn")
			}
			uiLog(envName(key)+" 安装完成", "ok")
			finishEnvWithErrors(nil)
		}()
	})
	w.Bind("installEnvAll", func() {
		go func() {
			errs := map[string]string{}
			for _, key := range []string{"python", "node", "webview"} {
				if ok, _ := checkOne(key); ok {
					continue
				}
				uiEnvUpdate(key, "installing", "正在安装…")
				uiLog("正在安装 "+envName(key)+"…", "step")
				if err := installDependency(key, uiLog); err != nil {
					errs[key] = "安装失败：" + err.Error()
					uiLog(envName(key)+" "+errs[key], "err")
					continue
				}
				refreshPath()
				if ok, detail := checkOne(key); ok {
					uiEnvUpdate(key, "ok", detail)
				} else {
					uiLog(envName(key)+" 已安装，重启本程序后生效", "warn")
				}
				uiLog(envName(key)+" 安装完成", "ok")
			}
			if ok, _ := checkOne("zalo"); !ok {
				uiLog("Zalo PC 需自行安装：点卡片「去下载」，或点「指定路径」选择已安装目录。", "warn")
			}
			finishEnvWithErrors(errs)
		}()
	})

	w.Bind("openZaloPage", func() { openURL("https://zalo.me/pc") })
	w.Bind("openURL", func(u string) { openURL(u) })

	// 手动指定 Zalo 安装目录：覆盖绿色版、自定义盘符、注册表未登记等情况
	w.Bind("pickZaloPath", func() string {
		ps := `$d=New-Object -TypeName System.Windows.Forms.FolderBrowserDialog; ` +
			`$d.Description='选择 Zalo 安装目录（通常是含 Zalo-版本号 子文件夹的那一层）'; ` +
			`if($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK){ $d.SelectedPath }`
		out, err := exec.Command("powershell", "-NoProfile", "-STA", "-Command",
			"Add-Type -AssemblyName System.Windows.Forms; "+ps).Output()
		if err != nil {
			return `""`
		}
		p := strings.TrimSpace(string(out))
		if p == "" {
			return `""`
		}
		if _, ok := probeZaloRoot(p); !ok {
			return jsQuote("错误：该目录下未找到 Zalo-<版本>\\resources\\app.asar，请重新选择")
		}
		if err := saveZaloRootOverride(p); err != nil {
			return jsQuote("保存路径失败：" + err.Error())
		}
		_ = os.Setenv("ZALOPC_INSTALL_ROOT", p)
		b, _ := json.Marshal(detectEnv())
		return jsQuote(string(b))
	})

	w.Bind("startInstall", func(daemon bool) {
		go func() {
			progress := func(pct int, step string) {
				uiEval(fmt.Sprintf("window.uiProgress(%d, %s);", pct, jsQuote(step)))
			}
			done := func(ok bool) {
				uiEval(fmt.Sprintf("window.uiDone(%t);", ok))
			}
			refreshPath()
			if err := runInstall(uiLog, progress, daemon); err != nil {
				uiLog("安装失败："+err.Error(), "err")
				done(false)
			} else {
				done(true)
			}
		}()
	})

	w.Bind("rollback", func() {
		go func() {
			uiEval("window.uiRollbackStart();")
			if err := runRollback(uiLog); err != nil {
				uiLog("还原失败："+err.Error(), "err")
			} else {
				uiLog("已还原原版 Zalo，重启后生效", "ok")
			}
			uiEval("window.uiRollbackDone();")
		}()
	})

	w.Bind("checkUpdate", func() string {
		client := &http.Client{Timeout: 6 * time.Second}
		req, _ := http.NewRequest("GET", "https://api.github.com/repos/vgmr-99/zalo-cn/releases/latest", nil)
		req.Header.Set("User-Agent", "zalocn-gui")
		resp, err := client.Do(req)
		if err != nil {
			return `{"new":false}`
		}
		defer resp.Body.Close()
		var rel struct {
			TagName string `json:"tag_name"`
			HTMLURL string `json:"html_url"`
		}
		if json.NewDecoder(resp.Body).Decode(&rel) != nil {
			return `{"new":false}`
		}
		latest := strings.TrimPrefix(rel.TagName, "v")
		b, _ := json.Marshal(map[string]interface{}{
			"new": versionGreater(latest, appVersion), "latest": latest,
			"current": appVersion, "url": rel.HTMLURL,
		})
		return string(b)
	})

	w.Bind("copyLog", func(text string) {
		tmp := filepath.Join(os.TempDir(), fmt.Sprintf("zalocn-log-%d.txt", os.Getpid()))
		_ = os.WriteFile(tmp, []byte(text), 0644)
		_ = exec.Command("powershell", "-NoProfile", "-Command",
			"Set-Clipboard -Value (Get-Content -Raw '"+escapePS(tmp)+"')").Run()
		_ = os.Remove(tmp)
	})
}

func versionGreater(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func jsQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
