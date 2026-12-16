package job

import (
	"context"
	"fmt"
	"sort"
)

// Job 定时任务：args 由调用方传入，自动调用来自 cron.yaml，手动调用来自命令行。
type Job interface {
	Name() string
	Run(ctx context.Context, args []string) error
}

var jobs = make(map[string]Job)

// Register 注册 job，重复名字直接 panic，尽早暴露配置错误。
func Register(j Job) {
	if j == nil {
		panic("job: register nil job")
	}
	name := j.Name()
	if name == "" {
		panic("job: register job with empty name")
	}
	if _, ok := jobs[name]; ok {
		panic("job: duplicate job: " + name)
	}
	jobs[name] = j
}

// Get 按名字取 job。
func Get(name string) (Job, bool) {
	j, ok := jobs[name]
	return j, ok
}

// Names 返回排序后的 job 名列表。
func Names() []string {
	names := make([]string, 0, len(jobs))
	for name := range jobs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ListJobs 列出所有可执行的 job。
func ListJobs() error {
	fmt.Println("available jobs:")
	for _, name := range Names() {
		fmt.Printf("  %s\n", name)
	}
	return nil
}
