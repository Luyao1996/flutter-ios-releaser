package envcheck

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"flutter-ios-releaser/internal/executor"
	"flutter-ios-releaser/internal/logger"
)

// CheckItem 表示一项环境检测
type CheckItem struct {
	Name    string
	Check   func() (string, bool)
	Hint    string // 检测失败时的提示
}

// RunDoctor 执行完整环境检测
func RunDoctor(projectDir string) {
	logger.Title("Flutter iOS Releaser - 环境检测")

	checks := []CheckItem{
		{
			Name:  "Flutter",
			Check: func() (string, bool) { return executor.GetVersion("flutter", "--version") },
			Hint:  "请安装 Flutter: https://docs.flutter.dev/get-started/install",
		},
		{
			Name:  "Xcode",
			Check: func() (string, bool) { return executor.GetVersion("xcodebuild", "-version") },
			Hint:  "请从 App Store 安装 Xcode",
		},
		{
			Name:  "CocoaPods",
			Check: func() (string, bool) { return executor.GetVersion("pod", "--version") },
			Hint:  "运行: sudo gem install cocoapods",
		},
		{
			Name:  "Fastlane",
			Check: func() (string, bool) { return executor.GetVersion("fastlane", "--version") },
			Hint:  "运行: sudo gem install fastlane",
		},
		{
			Name:  "Git",
			Check: func() (string, bool) { return executor.GetVersion("git", "--version") },
			Hint:  "请安装 Git: https://git-scm.com",
		},
		{
			Name:  "Ruby",
			Check: func() (string, bool) { return executor.GetVersion("ruby", "--version") },
			Hint:  "请安装 Ruby: https://www.ruby-lang.org",
		},
		{
			Name: "Fastlane 配置 (fastlane/Fastfile)",
			Check: func() (string, bool) {
				path := filepath.Join(projectDir, "fastlane", "Fastfile")
				if _, err := os.Stat(path); err == nil {
					return fmt.Sprintf("已找到: %s", path), true
				}
				// 也查找 ios/fastlane/Fastfile（Flutter 项目）
				path = filepath.Join(projectDir, "ios", "fastlane", "Fastfile")
				if _, err := os.Stat(path); err == nil {
					return fmt.Sprintf("已找到: %s", path), true
				}
				return "未找到 Fastfile", false
			},
			Hint: "运行 fastlane init 初始化 Fastlane 配置",
		},
		{
			Name: "iOS 项目结构",
			Check: func() (string, bool) {
				// 检查是否存在 ios/ 目录或 .xcworkspace
				iosDir := filepath.Join(projectDir, "ios")
				if info, err := os.Stat(iosDir); err == nil && info.IsDir() {
					return fmt.Sprintf("已找到: %s", iosDir), true
				}
				// 检查当前目录是否就是 iOS 项目
				matches, _ := filepath.Glob(filepath.Join(projectDir, "*.xcworkspace"))
				if len(matches) > 0 {
					return fmt.Sprintf("已找到: %s", matches[0]), true
				}
				return "未找到 iOS 项目目录", false
			},
			Hint: "请在 Flutter 项目根目录或 iOS 项目目录下运行本工具",
		},
		{
			Name: "pubspec.yaml (Flutter 项目)",
			Check: func() (string, bool) {
				path := filepath.Join(projectDir, "pubspec.yaml")
				if _, err := os.Stat(path); err == nil {
					return fmt.Sprintf("已找到: %s", path), true
				}
				return "未找到 pubspec.yaml", false
			},
			Hint: "请在 Flutter 项目根目录下运行本工具",
		},
	}

	passed := 0
	failed := 0

	for _, item := range checks {
		version, ok := item.Check()
		if ok {
			// 截取版本信息，避免过长
			display := version
			if len(display) > 80 {
				display = display[:80] + "..."
			}
			// 去掉换行
			display = strings.ReplaceAll(display, "\n", " ")
			logger.Success(fmt.Sprintf("%-35s %s", item.Name, display))
			passed++
		} else {
			logger.Fail(fmt.Sprintf("%-35s %s", item.Name, version))
			logger.Hint(item.Hint)
			failed++
		}
	}

	fmt.Println()
	if failed == 0 {
		logger.Success(fmt.Sprintf("所有检测通过 (%d/%d)", passed, passed+failed))
	} else {
		logger.Warn(fmt.Sprintf("通过 %d 项, 失败 %d 项", passed, failed))
	}
	fmt.Println()
}
