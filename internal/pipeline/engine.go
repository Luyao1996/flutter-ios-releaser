package pipeline

import (
	"fmt"

	"flutter-ios-releaser/internal/interact"
	"flutter-ios-releaser/internal/logger"
)

// Step 表示 pipeline 中的一个步骤
type Step struct {
	Name        string           // 步骤唯一标识（用于 --skip/--only）
	DisplayName string           // 显示名称
	Run         func() error     // 执行函数
}

// Engine Pipeline 执行引擎
type Engine struct {
	Steps []Step
}

// NewEngine 创建新的 pipeline 引擎
func NewEngine(steps []Step) *Engine {
	return &Engine{Steps: steps}
}

// RunAll 执行所有步骤
func (e *Engine) RunAll(skip []string, only []string) error {
	steps := e.filterSteps(skip, only)

	if len(steps) == 0 {
		logger.Warn("没有需要执行的步骤")
		return nil
	}

	total := len(steps)
	logger.Title(fmt.Sprintf("Flutter iOS Releaser - 共 %d 个步骤", total))

	// 输出将要执行的步骤
	for i, step := range steps {
		logger.Infof("  %d. %s", i+1, step.DisplayName)
	}
	fmt.Println()

	for i, step := range steps {
		logger.Step(i+1, total, step.DisplayName)
		fmt.Println()

		if err := step.Run(); err != nil {
			logger.Error(
				fmt.Sprintf("%s 失败", step.DisplayName),
				[]string{err.Error()},
				[]string{
					"检查上面的错误输出",
					"修复问题后可使用 --skip 跳过已完成的步骤重新运行",
				},
			)

			if !interact.ConfirmOrAbort("是否跳过此步骤继续执行?") {
				return fmt.Errorf("pipeline 在步骤 [%s] 中止", step.Name)
			}
			logger.Warn(fmt.Sprintf("已跳过 %s，继续执行...", step.DisplayName))
		} else {
			logger.Success(fmt.Sprintf("%s 完成", step.DisplayName))
		}
		fmt.Println()
	}

	logger.Title("所有步骤执行完毕!")
	return nil
}

// RunSingle 执行单个步骤
func (e *Engine) RunSingle(name string) error {
	for _, step := range e.Steps {
		if step.Name == name {
			logger.Step(1, 1, step.DisplayName)
			fmt.Println()
			if err := step.Run(); err != nil {
				logger.Error(
					fmt.Sprintf("%s 失败", step.DisplayName),
					[]string{err.Error()},
					nil,
				)
				return err
			}
			logger.Success(fmt.Sprintf("%s 完成", step.DisplayName))
			return nil
		}
	}
	return fmt.Errorf("未找到步骤: %s", name)
}

// ListSteps 列出所有可用步骤
func (e *Engine) ListSteps() {
	logger.Info("可用步骤:")
	fmt.Println()
	for _, step := range e.Steps {
		logger.Infof("  %-25s %s", step.Name, step.DisplayName)
	}
	fmt.Println()
}

// filterSteps 根据 skip/only 过滤步骤
func (e *Engine) filterSteps(skip []string, only []string) []Step {
	skipSet := toSet(skip)
	onlySet := toSet(only)

	var result []Step
	for _, step := range e.Steps {
		if len(onlySet) > 0 {
			if _, ok := onlySet[step.Name]; !ok {
				continue
			}
		}
		if _, ok := skipSet[step.Name]; ok {
			continue
		}
		result = append(result, step)
	}
	return result
}

func toSet(items []string) map[string]struct{} {
	set := make(map[string]struct{})
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}
