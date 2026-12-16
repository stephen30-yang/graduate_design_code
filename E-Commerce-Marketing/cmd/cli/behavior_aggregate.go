package cli

import (
	"context"
	"flag"

	applog "github.com/yangnp/E-Commerce-Marketing/utils/logger"
	"go.uber.org/zap"
)

// BehaviorAggregateJob 行为数据聚合任务（骨架，具体落库逻辑后续补）。
type BehaviorAggregateJob struct{}

func (j *BehaviorAggregateJob) Name() string { return "behavior-aggregate" }

func (j *BehaviorAggregateJob) Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet(j.Name(), flag.ContinueOnError)
	limit := fs.Int("limit", 100, "每批处理条数")
	dryRun := fs.Bool("dry-run", false, "只扫描不落库")
	if err := fs.Parse(args); err != nil {
		return err
	}

	applog.Warn(ctx, "behavior-aggregate is a placeholder job",
		zap.Int("limit", *limit),
		zap.Bool("dry_run", *dryRun),
	)
	return nil
}
