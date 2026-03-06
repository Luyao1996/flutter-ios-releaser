package fastlane

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"flutter-ios-releaser/internal/logger"
)

// Lane 表示一个 Fastlane lane
type Lane struct {
	Name        string
	Description string
}

// FindFastfile 在项目中查找 Fastfile 路径
func FindFastfile(projectDir string) string {
	candidates := []string{
		filepath.Join(projectDir, "fastlane", "Fastfile"),
		filepath.Join(projectDir, "ios", "fastlane", "Fastfile"),
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// ParseLanes 从 Fastfile 中解析所有 lane
func ParseLanes(fastfilePath string) ([]Lane, error) {
	data, err := os.ReadFile(fastfilePath)
	if err != nil {
		return nil, fmt.Errorf("无法读取 Fastfile: %w", err)
	}

	content := string(data)
	var lanes []Lane

	// 匹配格式: lane :name do  或  lane :name do |options|
	// 同时尝试捕获上方的 desc "..."
	laneRe := regexp.MustCompile(`(?m)^\s*lane\s+:(\w+)\s+do`)
	descRe := regexp.MustCompile(`(?m)^\s*desc\s+"([^"]*)"`)

	lines := strings.Split(content, "\n")

	for i, line := range lines {
		if matches := laneRe.FindStringSubmatch(line); matches != nil {
			lane := Lane{Name: matches[1]}
			// 向上查找最近的 desc
			if i > 0 {
				if descMatches := descRe.FindStringSubmatch(lines[i-1]); descMatches != nil {
					lane.Description = descMatches[1]
				}
			}
			lanes = append(lanes, lane)
		}
	}

	return lanes, nil
}

// DetectAndPrintLanes 检测并输出可用 lanes
func DetectAndPrintLanes(projectDir string) []Lane {
	fastfile := FindFastfile(projectDir)
	if fastfile == "" {
		logger.Warn("未找到 fastlane/Fastfile，将使用 xcodebuild fallback")
		return nil
	}

	logger.Success(fmt.Sprintf("找到 Fastfile: %s", fastfile))

	lanes, err := ParseLanes(fastfile)
	if err != nil {
		logger.Fail(fmt.Sprintf("解析 Fastfile 失败: %v", err))
		return nil
	}

	if len(lanes) == 0 {
		logger.Warn("Fastfile 中未找到任何 lane")
		return nil
	}

	fmt.Println()
	logger.Info("检测到以下 Fastlane lanes:")
	fmt.Println()
	for _, lane := range lanes {
		if lane.Description != "" {
			logger.Infof("  %-20s %s", lane.Name, lane.Description)
		} else {
			logger.Infof("  %s", lane.Name)
		}
	}
	fmt.Println()

	return lanes
}

// HasLane 检查是否存在指定 lane
func HasLane(lanes []Lane, name string) bool {
	for _, l := range lanes {
		if l.Name == name {
			return true
		}
	}
	return false
}
