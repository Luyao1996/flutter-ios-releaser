package testflight

import (
	"fmt"
	"time"

	"flutter-ios-releaser/internal/executor"
	"flutter-ios-releaser/internal/logger"
)

const (
	defaultPollInterval = 30 * time.Second
	defaultTimeout      = 30 * time.Minute
)

// PollOptions 轮询配置
type PollOptions struct {
	AppIdentifier string
	PollInterval  time.Duration
	Timeout       time.Duration
}

// WaitForProcessing 等待 TestFlight build 处理完成
// 使用 fastlane 的 latest_testflight_build_number 来检测
func WaitForProcessing(opts PollOptions) error {
	if opts.PollInterval == 0 {
		opts.PollInterval = defaultPollInterval
	}
	if opts.Timeout == 0 {
		opts.Timeout = defaultTimeout
	}

	logger.Info("等待 TestFlight build 处理中...")
	logger.Hint(fmt.Sprintf("轮询间隔: %s, 超时: %s", opts.PollInterval, opts.Timeout))
	fmt.Println()

	// 获取上传前的 build number 作为基线
	baselineBuild, _ := getLatestBuildNumber(opts.AppIdentifier)
	logger.Infof("当前最新 build number: %s", baselineBuild)

	start := time.Now()
	ticker := time.NewTicker(opts.PollInterval)
	defer ticker.Stop()

	attempt := 0
	for {
		select {
		case <-ticker.C:
			attempt++
			elapsed := time.Since(start).Round(time.Second)

			if elapsed > opts.Timeout {
				return fmt.Errorf("等待超时 (%s)，TestFlight build 仍未就绪", opts.Timeout)
			}

			currentBuild, err := getLatestBuildNumber(opts.AppIdentifier)
			if err != nil {
				logger.Warn(fmt.Sprintf("[%s] 第 %d 次查询失败: %v", elapsed, attempt, err))
				continue
			}

			if currentBuild != baselineBuild && currentBuild != "" {
				fmt.Println()
				logger.Success(fmt.Sprintf("TestFlight build 就绪! (build number: %s, 耗时: %s)", currentBuild, elapsed))
				return nil
			}

			logger.Infof("[%s] 第 %d 次查询 - 仍在处理中...", elapsed, attempt)
		}
	}
}

func getLatestBuildNumber(appIdentifier string) (string, error) {
	args := []string{
		"run", "latest_testflight_build_number",
	}
	if appIdentifier != "" {
		args = append(args, "--", fmt.Sprintf("app_identifier:%s", appIdentifier))
	}

	out, err := executor.RunSilent("fastlane", args...)
	if err != nil {
		return "", fmt.Errorf("fastlane 查询失败: %w", err)
	}
	return out, nil
}
