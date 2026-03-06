package cmd

import (
	"os"

	"flutter-ios-releaser/internal/pipeline"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "构建 Flutter iOS IPA 包",
	Long: `执行 Flutter iOS 构建流程，生成可上传的 IPA 文件。

  此命令会依次执行:
    1. flutter pub get   - 获取项目依赖
    2. flutter clean     - 清理旧构建缓存
    3. flutter build ipa - 构建 Release 版 IPA

  构建完成后，IPA 文件位于:
    build/ios/ipa/

  如果构建过程中遇到签名问题，CLI 会自动暂停并给出 Xcode 签名配置指引。`,

	Example: `  # 在 Flutter 项目根目录执行
  flutter-ios-releaser build

  # 构建完成后查看 IPA
  ls build/ios/ipa/

  # 如果只想 build 不想 clean，可使用 release --only:
  flutter-ios-releaser release --only flutter_pub_get --only flutter_build`,

	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		engine := pipeline.BuildDefaultPipeline(dir)
		engine.RunAll(nil, []string{"flutter_pub_get", "flutter_clean", "flutter_build"})
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
