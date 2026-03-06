package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "flutter-ios-releaser",
	Short: "Flutter iOS 应用自动化发布工具",
	Long: `Flutter iOS Releaser - Flutter iOS 应用自动化发布 CLI 工具

  自动化 Flutter + Fastlane + TestFlight 发布流程。
  支持环境检测、构建、上传、TestFlight 等待等完整发布周期。

  核心功能:
    • 自动检测开发环境 (Flutter, Xcode, Fastlane, CocoaPods 等)
    • 自动执行 Flutter build ipa
    • 自动解析 Fastlane 配置并上传到 TestFlight
    • 自动轮询等待 TestFlight build 处理完成
    • 完整 Pipeline 支持 --skip / --only 灵活控制
    • 遇到需要人工操作时自动暂停并给出指引

  快速开始:
    1. cd 到你的 Flutter 项目根目录
    2. 运行 flutter-ios-releaser doctor 检测环境
    3. 运行 flutter-ios-releaser release 执行完整发布`,

	Example: `  # 检测开发环境是否就绪
  flutter-ios-releaser doctor

  # 执行完整发布流程 (git pull → build → upload → 等待 TestFlight)
  flutter-ios-releaser release

  # 只构建 IPA，不上传
  flutter-ios-releaser build

  # 只上传到 TestFlight
  flutter-ios-releaser upload

  # 跳过 git pull 和 clean，直接 build + upload
  flutter-ios-releaser release --skip git_pull --skip flutter_clean

  # 只执行 build 和 upload 步骤
  flutter-ios-releaser release --only flutter_build --only fastlane_upload

  # 执行指定的单个步骤
  flutter-ios-releaser run fastlane_upload

  # 查看所有可用步骤
  flutter-ios-releaser run --list`,

	Version: "0.1.0",
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.SetVersionTemplate(`Flutter iOS Releaser v{{.Version}}
`)
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
