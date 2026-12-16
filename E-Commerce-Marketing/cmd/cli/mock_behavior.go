package cli

import (
	"context"
	"flag"

	applog "github.com/yangnp/E-Commerce-Marketing/utils/logger"
	"go.uber.org/zap"
)

// MockBehaviorJob mock 行为数据任务（骨架，具体写库逻辑后续补）。
type MockBehaviorJob struct{}

func (j *MockBehaviorJob) Name() string { return "mock-behavior" }

func (j *MockBehaviorJob) Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet(j.Name(), flag.ContinueOnError)
	count := fs.Int("count", 100, "生成条数")
	if err := fs.Parse(args); err != nil {
		return err
	}

	applog.Warn(ctx, "mock-behavior is a placeholder job", zap.Int("count", *count))
	return nil
}
