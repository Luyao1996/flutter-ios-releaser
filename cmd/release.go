package cmd

import (
	"os"

	"flutter-ios-releaser/internal/pipeline"

	"github.com/spf13/cobra"
)

var (
	releaseSkip []string
	releaseOnly []string
)

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "执行完整的 iOS 发布流程",
	Long: `执行从代码拉取到 TestFlight 上线的完整自动化发布流程。

  默认 Pipeline (按顺序执行):
    1. git_pull          - Git Pull 拉取最新代码
    2. flutter_pub_get   - Flutter Pub Get 获取依赖
    3. flutter_clean     - Flutter Clean 清理缓存
    4. flutter_build     - Flutter Build IPA 构建 iOS 包
    5. fastlane_upload   - Fastlane Upload 上传到 TestFlight
    6. wait_testflight   - Wait TestFlight 等待处理完成

  Pipeline 控制:
    使用 --skip 跳过指定步骤 (可多次使用)
    使用 --only 只执行指定步骤 (可多次使用)

  错误处理:
    任何步骤失败时，CLI 会:
      1. 输出错误原因和可能的解决建议
      2. 询问是否跳过当前步骤继续执行
      3. 如果选择不跳过，则中止整个 pipeline`,

	Example: `  # 执行完整发布流程
  flutter-ios-releaser release

  # 跳过 git pull (代码已是最新)
  flutter-ios-releaser release --skip git_pull

  # 跳过 clean 和 pub get (依赖已就绪)
  flutter-ios-releaser release --skip flutter_clean --skip flutter_pub_get

  # 只执行 build + upload (已 pull 和 clean 过)
  flutter-ios-releaser release --only flutter_build --only fastlane_upload

  # 只执行上传和等待
  flutter-ios-releaser release --only fastlane_upload --only wait_testflight

  # 可用步骤名称:
  #   git_pull, flutter_pub_get, flutter_clean,
  #   flutter_build, fastlane_upload, wait_testflight`,

	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		engine := pipeline.BuildDefaultPipeline(dir)
		engine.RunAll(releaseSkip, releaseOnly)
	},
}

func init() {
	releaseCmd.Flags().StringArrayVar(&releaseSkip, "skip", nil,
		"跳过指定步骤 (可多次使用，如: --skip git_pull --skip flutter_clean)")
	releaseCmd.Flags().StringArrayVar(&releaseOnly, "only", nil,
		"只执行指定步骤 (可多次使用，如: --only flutter_build --only fastlane_upload)")
	rootCmd.AddCommand(releaseCmd)
}
