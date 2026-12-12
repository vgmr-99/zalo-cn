package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// isUserDataFile 用户数据文件：首次安装写入，后续重装保留
func isUserDataFile(rel string) bool {
	switch strings.ToLower(filepath.ToSlash(rel)) {
	case "trans_cache.json", "corpus.json", "inline.json", "overrides.json":
		return true
	}
	return false
}

//go:embed index.html
var uiHTML string

//go:embed payload
var payloadFS embed.FS

// releasePayload 把内嵌的汉化工程（payload/）整棵树写到目标目录，
// 用于首次安装或升级时覆盖 work 文件夹里的脚本与词库。
func releasePayload(workDir string) error {
	return fs.WalkDir(payloadFS, "payload", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("payload", path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		dst := filepath.Join(workDir, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		// 翻译缓存是运行时累积的用户数据：重装/升级时不能清空，否则要重新联网翻译整本词库。
		if isUserDataFile(rel) && fileExists(dst) {
			return nil
		}
		data, err := payloadFS.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0644)
	})
}
