package logger

import (
	"fmt"

	"github.com/fatih/color"
)

var (
	green  = color.New(color.FgGreen, color.Bold)
	red    = color.New(color.FgRed, color.Bold)
	yellow = color.New(color.FgYellow, color.Bold)
	cyan   = color.New(color.FgCyan, color.Bold)
	white  = color.New(color.FgWhite, color.Bold)
	dim    = color.New(color.FgHiBlack)
)

// Step 输出步骤标题，例如 [STEP 1/6] Checking environment
func Step(current, total int, msg string) {
	cyan.Printf("[STEP %d/%d] ", current, total)
	white.Println(msg)
}

// Success 输出成功信息
func Success(msg string) {
	green.Print("  ✔ ")
	fmt.Println(msg)
}

// Fail 输出失败信息
func Fail(msg string) {
	red.Print("  ✘ ")
	fmt.Println(msg)
}

// Warn 输出警告信息
func Warn(msg string) {
	yellow.Print("  ⚠ ")
	fmt.Println(msg)
}

// Info 输出普通信息
func Info(msg string) {
	fmt.Printf("  %s\n", msg)
}

// Infof 格式化输出普通信息
func Infof(format string, args ...interface{}) {
	fmt.Printf("  "+format+"\n", args...)
}

// Hint 输出提示信息（灰色）
func Hint(msg string) {
	dim.Printf("  %s\n", msg)
}

// Title 输出大标题
func Title(msg string) {
	fmt.Println()
	cyan.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	cyan.Printf("  %s\n", msg)
	cyan.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
}

// Error 输出错误块
func Error(title string, reasons []string, suggestions []string) {
	fmt.Println()
	red.Printf("  ❌ %s\n", title)

	if len(reasons) > 0 {
		fmt.Println()
		yellow.Println("  可能原因:")
		for _, r := range reasons {
			fmt.Printf("    • %s\n", r)
		}
	}

	if len(suggestions) > 0 {
		fmt.Println()
		green.Println("  建议操作:")
		for _, s := range suggestions {
			fmt.Printf("    → %s\n", s)
		}
	}
	fmt.Println()
}
