package cmd

import (
	"os"

	"flutter-ios-releaser/internal/pipeline"

	"github.com/spf13/cobra"
)

var uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "上传 IPA 到 TestFlight",
	Long: `将已构建的 IPA 上传到 App Store Connect / TestFlight。

  上传方式 (自动选择):
    • 优先使用 Fastlane  - 自动检测 Fastfile 中的 beta/testflight/upload lane
    • Fallback xcrun     - 如果没有 Fastlane 配置，使用 xcrun altool 上传

  Fastlane 自动检测:
    CLI 会自动解析 fastlane/Fastfile，按优先级查找以下 lane:
      beta → testflight → upload → release
    如果找到则自动选择，否则弹出交互式列表让你选择。

  需要准备:
    • 已完成 flutter build ipa (IPA 文件已生成)
    • Apple Developer 账号已登录
    • 如使用 xcrun: 需要 App-Specific Password`,

	Example: `  # 上传 (自动检测 Fastlane lane)
  flutter-ios-releaser upload

  # 上传后自动等待 TestFlight 处理 (使用 release)
  flutter-ios-releaser release --only fastlane_upload --only wait_testflight

  # 如果 Fastlane 未配置，CLI 会引导你使用 xcrun altool 上传`,

	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		engine := pipeline.BuildDefaultPipeline(dir)
		engine.RunAll(nil, []string{"fastlane_upload"})
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}
