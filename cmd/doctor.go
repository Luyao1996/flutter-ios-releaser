package cmd

import (
	"os"

	"flutter-ios-releaser/internal/envcheck"
	"flutter-ios-releaser/internal/fastlane"

	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "检测开发环境是否满足 iOS 发布要求",
	Long: `检测当前系统的开发环境配置，确认所有 iOS 发布所需工具已正确安装。

  检测项目包括:
    • Flutter SDK        是否已安装并可用
    • Xcode              是否已安装 (xcodebuild)
    • CocoaPods          是否已安装 (pod)
    • Fastlane           是否已安装
    • Git                是否已安装
    • Ruby               是否已安装
    • Fastlane 配置      项目中是否存在 fastlane/Fastfile
    • iOS 项目结构       是否存在 ios/ 目录或 .xcworkspace
    • pubspec.yaml       是否为 Flutter 项目

  同时会自动解析 Fastfile，列出所有可用的 Fastlane lanes。`,

	Example: `  # 在 Flutter 项目根目录运行
  cd ~/projects/my_flutter_app
  flutter-ios-releaser doctor

  # 输出示例:
  #   ✔ Flutter                           Flutter 3.19.0
  #   ✔ Xcode                             Xcode 15.2
  #   ✔ CocoaPods                         1.14.3
  #   ✔ Fastlane                          fastlane 2.219.0
  #   ✘ Fastlane 配置 (fastlane/Fastfile) 未找到 Fastfile
  #     运行 fastlane init 初始化 Fastlane 配置`,

	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		envcheck.RunDoctor(dir)
		fastlane.DetectAndPrintLanes(dir)
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
