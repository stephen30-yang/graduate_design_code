package main

import (
	"github.com/yangnp/E-Commerce-Marketing/cmd/cli"
	"github.com/yangnp/E-Commerce-Marketing/cmd/job"
)

// 本文件只负责注册子命令；Job 接口和注册表见 cmd/job。
func init() {
	job.Register(&cli.BehaviorAggregateJob{})
	job.Register(&cli.MockBehaviorJob{})
}
