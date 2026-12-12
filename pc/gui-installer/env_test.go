package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectEnv(t *testing.T) {
	envs := detectEnv()
	if len(envs) != 4 {
		t.Fatalf("want 4 env items, got %d", len(envs))
	}
	t.Logf("envs: %+v", envs)
	for _, e := range envs {
		if e.State != "ok" {
			t.Logf("WARN: %s is %s (%s)", e.Name, e.State, e.Detail)
		}
	}
}

func TestFindZaloInstall(t *testing.T) {
	inst, err := findZaloInstall()
	if err != nil {
		t.Logf("Zalo not found (acceptable on clean machine): %v", err)
		return
	}
	t.Logf("root=%s version=%s exe=%s", inst.Root, inst.Version, inst.Exe)
	if !fileExists(inst.Asar) {
		t.Fatalf("asar missing: %s", inst.Asar)
	}
}

// TestProbeZaloRootFromScratch 从零构造假安装目录，验证路径探测不依赖作者本机
func TestProbeZaloRootFromScratch(t *testing.T) {
	base, err := os.MkdirTemp("", "zalocn-zalo-root-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(base)
	ver := filepath.Join(base, "Zalo-26.12.10", "resources")
	if err := os.MkdirAll(ver, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ver, "app.asar"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "Zalo-26.12.10", "Zalo.exe"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	inst, ok := probeZaloRoot(base)
	if !ok {
		t.Fatal("probeZaloRoot failed")
	}
	if inst.Version != "Zalo-26.12.10" {
		t.Fatalf("version=%q", inst.Version)
	}
	if inst.Root != base {
		t.Fatalf("root=%q want %q", inst.Root, base)
	}
	if !fileExists(inst.Exe) {
		t.Fatal("exe not found")
	}
}

func TestVersionGreater(t *testing.T) {
	cases := [][3]string{{"1.0.1", "1.0.0", "true"}, {"1.0.0", "1.0.1", "false"}, {"1.1.0", "1.0.9", "true"}, {"1.0.0", "1.0.0", "false"}}
	for _, c := range cases {
		got := versionGreater(c[0], c[1])
		if strconvBool(got) != c[2] {
			t.Errorf("versionGreater(%s,%s)=%v want %s", c[0], c[1], got, c[2])
		}
	}
}

func strconvBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestReleasePayload(t *testing.T) {
	tmp, err := os.MkdirTemp("", "zalocn-payload-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	if err := releasePayload(tmp); err != nil {
		t.Fatalf("releasePayload: %v", err)
	}
	for _, f := range []string{"auto_patch.py", "01_parse.py", "zh_dict.json", "translate/zalocn-translate.js", "watch_zh.vbs"} {
		if !fileExists(filepath.Join(tmp, f)) {
			t.Fatalf("missing released file: %s", f)
		}
	}
}

func TestReleasePayloadKeepsCache(t *testing.T) {
	tmp, err := os.MkdirTemp("", "zalocn-payload-cache")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	cache := filepath.Join(tmp, "trans_cache.json")
	marker := `{"user_marker":"keep-me"}`
	if err := os.WriteFile(cache, []byte(marker), 0644); err != nil {
		t.Fatal(err)
	}
	if err := releasePayload(tmp); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cache)
	if !strings.Contains(string(b), "keep-me") {
		t.Fatalf("user cache was overwritten: %s", string(b)[:80])
	}
}

func TestJsQuote(t *testing.T) {
	got := jsQuote("hello\n\"world\"")
	want := `"hello\n\"world\""`
	if got != want {
		t.Fatalf("jsQuote = %s, want %s", got, want)
	}
}
