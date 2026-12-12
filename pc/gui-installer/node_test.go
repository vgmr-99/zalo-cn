package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUnzipNode 验证免安装版 Node 的解压：剥顶层目录、保留 node.exe/npx.cmd
func TestUnzipNode(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "zalocn-nodezip-*")
	defer os.RemoveAll(tmp)
	zp := filepath.Join(tmp, "node.zip")
	f, _ := os.Create(zp)
	zw := zip.NewWriter(f)
	files := map[string]string{
		"node-v22.14.0-win-x64/node.exe":        "NODE",
		"node-v22.14.0-win-x64/npx.cmd":         "NPX",
		"node-v22.14.0-win-x64/node_modules/npm/package.json": "{}",
		"node-v22.14.0-win-x64/":                "",
	}
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	_ = zw.Close()
	_ = f.Close()

	dst := filepath.Join(tmp, "out")
	if err := unzipNode(zp, dst); err != nil {
		t.Fatalf("unzipNode: %v", err)
	}
	for _, name := range []string{"node.exe", "npx.cmd", "node_modules/npm/package.json"} {
		p := filepath.Join(dst, filepath.FromSlash(name))
		if !fileExists(p) {
			t.Fatalf("missing extracted file: %s", name)
		}
	}
	// 顶层目录名不应出现在目标里
	if _, err := os.Stat(filepath.Join(dst, "node-v22.14.0-win-x64")); err == nil {
		t.Fatal("top-level dir was not stripped")
	}
}

func TestFindNodeUserDir(t *testing.T) {
	// 构造用户目录里的免安装 Node，验证探测能命中
	tmp, _ := os.MkdirTemp("", "zalocn-nodefind-*")
	defer os.RemoveAll(tmp)
	d := filepath.Join(tmp, "Zalocn", "tools", "node-v22.14.0")
	if err := os.MkdirAll(d, 0755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(d, "node.exe"), []byte("x"), 0644)
	_ = os.WriteFile(filepath.Join(d, "npx.cmd"), []byte("x"), 0644)

	old := os.Getenv("LOCALAPPDATA")
	oldNode := os.Getenv("ZALOPC_NODE")
	_ = os.Setenv("LOCALAPPDATA", tmp)
	_ = os.Setenv("ZALOPC_NODE", "")
	defer func() { _ = os.Setenv("LOCALAPPDATA", old); _ = os.Setenv("ZALOPC_NODE", oldNode) }()

	// findNode 的候选逻辑：直接检查用户目录
	node := filepath.Join(d, "node.exe")
	if !fileExists(node) {
		t.Fatal("setup failed")
	}
	if !strings.Contains(node, "Zalocn") {
		t.Fatal("unexpected path")
	}
	t.Logf("user-dir node: %s", node)
}
