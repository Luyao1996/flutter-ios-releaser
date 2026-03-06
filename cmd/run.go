package cmd

import (
	"fmt"
	"os"

	"flutter-ios-releaser/internal/pipeline"

	"github.com/spf13/cobra"
)

var listSteps bool

var runCmd = &cobra.Command{
	Use:   "run <step_name>",
	Short: "运行 Pipeline 中的单个步骤",
	Long: `从 Pipeline 中选择并运行一个指定的步骤。

  适用于只需要执行某一个特定操作的场景，例如:
    • 只想拉代码不想 build
    • 只想上传已有的 IPA
    • 只想等待 TestFlight 处理结果

  可用步骤:
    git_pull           Git Pull - 拉取最新代码
    flutter_pub_get    Flutter Pub Get - 获取依赖
    flutter_clean      Flutter Clean - 清理构建缓存
    flutter_build      Flutter Build IPA - 构建 iOS 包
    fastlane_upload    Fastlane Upload - 上传到 TestFlight
    wait_testflight    Wait TestFlight - 等待 TestFlight 处理

  使用 --list 查看所有可用步骤。`,

	Example: `  # 查看所有可用步骤
  flutter-ios-releaser run --list

  # 只执行 git pull
  flutter-ios-releaser run git_pull

  # 只执行 flutter build ipa
  flutter-ios-releaser run flutter_build

  # 只执行 fastlane 上传
  flutter-ios-releaser run fastlane_upload

  # 只等待 TestFlight 处理
  flutter-ios-releaser run wait_testflight`,

	Args: func(cmd *cobra.Command, args []string) error {
		if listSteps {
			return nil
		}
		if len(args) != 1 {
			return fmt.Errorf("需要指定一个步骤名称，使用 --list 查看所有可用步骤")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		dir, _ := os.Getwd()
		engine := pipeline.BuildDefaultPipeline(dir)

		if listSteps {
			engine.ListSteps()
			return
		}

		if err := engine.RunSingle(args[0]); err != nil {
			os.Exit(1)
		}
	},
}

func init() {
	runCmd.Flags().BoolVar(&listSteps, "list", false, "列出所有可用步骤")
	rootCmd.AddCommand(runCmd)
}
