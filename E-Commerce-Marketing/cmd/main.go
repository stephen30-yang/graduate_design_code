package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/yangnp/E-Commerce-Marketing/cmd/cli"
	"github.com/yangnp/E-Commerce-Marketing/cmd/job"
	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
	applog "github.com/yangnp/E-Commerce-Marketing/utils/logger"
)

func main() {
	if err := execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func execute(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: marketing-cli <jobs|job|cron> ...")
	}

	switch args[0] {
	case "jobs":
		return job.ListJobs()
	case "job":
		if len(args) < 2 {
			return fmt.Errorf("usage: job <name> [args...]")
		}
		return runJob(args[1], args[2:])
	case "cron":
		if len(args) < 2 {
			return fmt.Errorf("usage: cron <print|install|uninstall|start|stop> [name...]")
		}
		return cli.Cron(args[1], args[2:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runJob(name string, jobArgs []string) error {
	j, ok := job.Get(name)
	if !ok {
		return fmt.Errorf("unknown job %q (run `jobs` to list)", name)
	}

	if _, err := load_config.LoadAll(); err != nil {
		return err
	}
	if err := applog.Init(); err != nil {
		return err
	}
	defer applog.Sync()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runID := fmt.Sprintf("%s-%s", name, time.Now().Format("20060102150405"))
	ctx = applog.WithTraceID(ctx, runID)

	start := time.Now()
	applog.Info(ctx, "job start",
		zap.String("job", name),
		zap.Strings("args", jobArgs),
		zap.String("run_id", runID),
	)
	if err := j.Run(ctx, jobArgs); err != nil {
		applog.Error(ctx, "job failed",
			zap.String("job", name),
			zap.Error(err),
			zap.Duration("cost", time.Since(start)),
		)
		return err
	}
	applog.Info(ctx, "job finished",
		zap.String("job", name),
		zap.Duration("cost", time.Since(start)),
	)
	return nil
}
