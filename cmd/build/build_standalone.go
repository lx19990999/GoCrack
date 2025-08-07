package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// BuildStandalone 构建跨平台版本的GoCrack
func buildStandalone() {
	// 确保在正确的目录中
	projectRoot := filepath.Join(filepath.Dir(os.Args[0]), "..", "..")
	err := os.Chdir(projectRoot)
	if err != nil {
		fmt.Printf("切换目录失败: %v\n", err)
		os.Exit(1)
	}

	// 创建输出目录
	os.MkdirAll("build/bin", 0755)

	// 编译Windows版本
	fmt.Println("正在编译Windows版本...")
	cmd := exec.Command("wails", "build", "-platform", "windows/amd64")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Printf("Windows版本编译失败: %v\n", err)
	}

	// 编译Linux版本
	fmt.Println("正在编译Linux版本...")
	cmd = exec.Command("wails", "build", "-platform", "linux/amd64")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Printf("Linux版本编译失败: %v\n", err)
	}

	// 编译macOS版本
	fmt.Println("正在编译macOS版本...")
	cmd = exec.Command("wails", "build", "-platform", "darwin/universal")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Printf("macOS版本编译失败: %v\n", err)
	}

	fmt.Println("编译完成！独立可执行文件位于build/bin目录下")
}