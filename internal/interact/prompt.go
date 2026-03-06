package interact

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
)

var yellow = color.New(color.FgYellow, color.Bold)

// Confirm 询问用户是否继续
func Confirm(msg string) bool {
	result := false
	prompt := &survey.Confirm{
		Message: msg,
		Default: true,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

// ConfirmOrAbort 询问用户是否继续，否则退出
func ConfirmOrAbort(msg string) bool {
	return Confirm(msg)
}

// Pause 暂停执行并指导用户手动操作
func Pause(title string, instructions []string) {
	fmt.Println()
	yellow.Println("  ⏸  需要手动操作")
	yellow.Printf("  %s\n", title)
	fmt.Println()

	for _, inst := range instructions {
		fmt.Printf("    %s\n", inst)
	}
	fmt.Println()

	prompt := &survey.Input{
		Message: "完成后按回车继续...",
	}
	var dummy string
	_ = survey.AskOne(prompt, &dummy)
}

// AskPassword 提示用户输入密码/密钥
func AskPassword(msg string) string {
	var result string
	prompt := &survey.Password{
		Message: msg,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

// AskInput 提示用户输入文本
func AskInput(msg string, defaultVal string) string {
	var result string
	prompt := &survey.Input{
		Message: msg,
		Default: defaultVal,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}

// SelectOne 单选列表
func SelectOne(msg string, options []string) string {
	var result string
	prompt := &survey.Select{
		Message: msg,
		Options: options,
	}
	_ = survey.AskOne(prompt, &result)
	return result
}
