package pipeline

import (
	"flutter-ios-releaser/internal/executor"
	"flutter-ios-releaser/internal/fastlane"
	"flutter-ios-releaser/internal/interact"
	"flutter-ios-releaser/internal/logger"
	"flutter-ios-releaser/internal/testflight"
)

// BuildDefaultPipeline 构建默认的完整发布 pipeline
func BuildDefaultPipeline(projectDir string) *Engine {
	steps := []Step{
		{
			Name:        "git_pull",
			DisplayName: "Git Pull - 拉取最新代码",
			Run: func() error {
				return executor.Run("git", "pull", "--rebase")
			},
		},
		{
			Name:        "flutter_pub_get",
			DisplayName: "Flutter Pub Get - 获取依赖",
			Run: func() error {
				return executor.Run("flutter", "pub", "get")
			},
		},
		{
			Name:        "flutter_clean",
			DisplayName: "Flutter Clean - 清理构建缓存",
			Run: func() error {
				return executor.Run("flutter", "clean")
			},
		},
		{
			Name:        "flutter_build",
			DisplayName: "Flutter Build IPA - 构建 iOS 包",
			Run:         buildFlutterIPA,
		},
		{
			Name:        "fastlane_upload",
			DisplayName: "Fastlane Upload - 上传到 TestFlight",
			Run: func() error {
				return runFastlaneUpload(projectDir)
			},
		},
		{
			Name:        "wait_testflight",
			DisplayName: "Wait TestFlight - 等待 TestFlight 处理",
			Run: func() error {
				return testflight.WaitForProcessing(testflight.PollOptions{})
			},
		},
	}
	return NewEngine(steps)
}

func buildFlutterIPA() error {
	logger.Info("开始构建 Flutter IPA...")
	err := executor.Run("flutter", "build", "ipa", "--release")
	if err != nil {
		// 检查是否需要手动操作
		logger.Warn("如果构建失败是因为签名问题，请检查以下内容:")
		logger.Hint("1. 在 Xcode 中打开 ios/Runner.xcworkspace")
		logger.Hint("2. 确认 Signing & Capabilities 配置正确")
		logger.Hint("3. 确保已安装有效的 Provisioning Profile")

		if interact.ConfirmOrAbort("是否需要先手动处理签名问题?") {
			interact.Pause("请完成 Xcode 签名配置", []string{
				"1. 打开 Xcode: open ios/Runner.xcworkspace",
				"2. 选择 Runner target → Signing & Capabilities",
				"3. 选择正确的 Team 和 Provisioning Profile",
				"4. 完成后回到终端按回车继续",
			})
			// 重试构建
			return executor.Run("flutter", "build", "ipa", "--release")
		}
		return err
	}
	return nil
}

func runFastlaneUpload(projectDir string) error {
	fastfile := fastlane.FindFastfile(projectDir)

	if fastfile == "" {
		logger.Warn("未找到 Fastlane 配置，使用 xcrun altool 上传")
		return uploadWithXcrun()
	}

	lanes := fastlane.DetectAndPrintLanes(projectDir)
	if len(lanes) == 0 {
		logger.Warn("Fastfile 中无可用 lane，使用 xcrun altool 上传")
		return uploadWithXcrun()
	}

	// 尝试自动选择上传相关的 lane
	uploadLanes := []string{"beta", "testflight", "upload", "release"}
	var selectedLane string

	for _, name := range uploadLanes {
		if fastlane.HasLane(lanes, name) {
			selectedLane = name
			break
		}
	}

	if selectedLane == "" {
		// 让用户选择
		laneNames := make([]string, len(lanes))
		for i, l := range lanes {
			laneNames[i] = l.Name
		}
		selectedLane = interact.SelectOne("请选择要执行的 Fastlane lane:", laneNames)
	} else {
		logger.Infof("自动选择 lane: %s", selectedLane)
		if !interact.Confirm("确认执行此 lane?") {
			laneNames := make([]string, len(lanes))
			for i, l := range lanes {
				laneNames[i] = l.Name
			}
			selectedLane = interact.SelectOne("请选择要执行的 Fastlane lane:", laneNames)
		}
	}

	return executor.Run("fastlane", selectedLane)
}

func uploadWithXcrun() error {
	logger.Info("使用 xcrun altool 上传 IPA 到 App Store Connect")
	logger.Hint("需要 App-Specific Password")

	interact.Pause("需要 Apple App-Specific Password", []string{
		"1. 打开 https://appleid.apple.com/account/manage",
		"2. 登录你的 Apple ID",
		"3. 在「App 专用密码」中生成新密码",
		"4. 复制密码备用",
	})

	appleID := interact.AskInput("请输入 Apple ID (邮箱):", "")
	password := interact.AskPassword("请输入 App-Specific Password:")

	return executor.Run("xcrun", "altool",
		"--upload-app",
		"-f", "build/ios/ipa/*.ipa",
		"-u", appleID,
		"-p", password,
		"--type", "ios",
	)
}
