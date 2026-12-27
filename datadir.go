package main

import (
	"os"
	"path/filepath"
	"strings"
)

// resolveDataDir 决定本次运行的数据目录：
//   - 环境变量 YOURFILESEARCH_DATA_DIR 优先（调试 / 测试隔离）；
//   - 默认放在 exe 同级的 data 目录（绿色便携，数据库、日志、WebView 缓存都在这里）；
//   - exe 所在目录不可写（例如装在 Program Files）时退回 %APPDATA%\YourFileSearch\data。
func resolveDataDir() (string, error) {
	if v := strings.TrimSpace(os.Getenv("YOURFILESEARCH_DATA_DIR")); v != "" {
		abs, err := filepath.Abs(v)
		if err != nil {
			return "", err
		}
		return abs, nil
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir := filepath.Dir(exe)
		if dirWritable(exeDir) {
			return filepath.Join(exeDir, "data"), nil
		}
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "YourFileSearch", "data"), nil
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".yfs-wtest-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}
