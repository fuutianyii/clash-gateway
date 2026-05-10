package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func GetClashConfigDir() (string, error) {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appData, "io.github.clash-verge-rev.clash-verge-rev"), nil
}

func BackupConfig(dstDir string) error {
	src, err := GetClashConfigDir()
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("Clash config directory not found: %s", src)
	}
	if dstDir == "" {
		dstDir = filepath.Join(".", "backup")
	}
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}
	return copyDir(src, dstDir)
}

func RestoreConfig(srcDir string) error {
	dst, err := GetClashConfigDir()
	if err != nil {
		return err
	}
	if srcDir == "" {
		srcDir = filepath.Join(".", "backup")
	}
	if _, err := os.Stat(srcDir); os.IsNotExist(err) {
		return fmt.Errorf("backup directory not found: %s", srcDir)
	}
	return copyDir(srcDir, dst)
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relPath, _ := filepath.Rel(src, path)
		destPath := filepath.Join(dst, relPath)
		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}
		return copyFile(path, destPath)
	})
}

func copyFile(src, dst string) error {
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()
	d, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer d.Close()
	_, err = io.Copy(d, s)
	return err
}
