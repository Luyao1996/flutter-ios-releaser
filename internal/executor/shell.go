package executor

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"flutter-ios-releaser/internal/logger"
)

// Run 执行 shell 命令，实时输出 stdout/stderr
func Run(name string, args ...string) error {
	logger.Hint(fmt.Sprintf("$ %s %s", name, strings.Join(args, " ")))

	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed: %s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// RunSilent 执行 shell 命令，捕获输出但不打印
func RunSilent(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// RunWithOutput 执行 shell 命令，同时实时输出并捕获 stdout
func RunWithOutput(name string, args ...string) (string, error) {
	logger.Hint(fmt.Sprintf("$ %s %s", name, strings.Join(args, " ")))

	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}

	if err := cmd.Start(); err != nil {
		return "", err
	}

	output, _ := io.ReadAll(stdout)
	os.Stdout.Write(output)

	if err := cmd.Wait(); err != nil {
		return string(output), fmt.Errorf("command failed: %s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(output)), nil
}

// CommandExists 检测命令是否存在
func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// GetVersion 获取命令版本信息
func GetVersion(name string, args ...string) (string, bool) {
	out, err := RunSilent(name, args...)
	if err != nil {
		return "", false
	}
	// 取第一行
	lines := strings.SplitN(out, "\n", 2)
	return strings.TrimSpace(lines[0]), true
}
