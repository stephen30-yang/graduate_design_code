package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yangnp/E-Commerce-Marketing/cmd/job"
	"github.com/yangnp/E-Commerce-Marketing/utils/load_config"
)

const (
	cronBegin      = "# >>> marketing-cli jobs >>>"
	cronEnd        = "# <<< marketing-cli jobs <<<"
	jobBeginPrefix = "# >>> marketing-cli job: "
	jobEndPrefix   = "# <<< marketing-cli job: "
)

type cronEntry struct {
	Name string
	Line string
}

// Cron 处理 crontab 配置：
// print / install / uninstall / start <names...> / stop <names...>
func Cron(action string, args []string) error {
	switch action {
	case "print":
		return cronPrint()
	case "install":
		return cronInstall()
	case "uninstall":
		return cronUninstall()
	case "start":
		return cronStart(args)
	case "stop":
		return cronStop(args)
	default:
		return fmt.Errorf("usage: cron <print|install|uninstall|start|stop> [name...]")
	}
}

func cronPrint() error {
	block, err := buildCronBlock()
	if err != nil {
		return err
	}
	fmt.Print(block)
	return nil
}

func buildCronBlock() (string, error) {
	entries, err := loadCronEntries()
	if err != nil {
		return "", err
	}
	return buildEntriesBlock(entries), nil
}

func loadCronEntries() ([]cronEntry, error) {
	cfg, err := load_config.LoadCron()
	if err != nil {
		return nil, err
	}

	root, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working dir: %w", err)
	}
	script := shellQuote(filepath.Join(root, "script", "cli.sh"))
	logFile := shellQuote(filepath.Join(root, "logs", "cron.log"))

	seen := make(map[string]bool)
	entries := make([]cronEntry, 0, len(cfg.Jobs))
	for _, j := range cfg.Jobs {
		if j.Name == "" {
			return nil, fmt.Errorf("cron.yaml: job name is empty")
		}
		if seen[j.Name] {
			return nil, fmt.Errorf("cron.yaml: duplicate job %q", j.Name)
		}
		seen[j.Name] = true

		if _, ok := job.Get(j.Name); !ok {
			return nil, fmt.Errorf("cron.yaml: job %q is not registered", j.Name)
		}

		if !j.AutonomousRun {
			if strings.TrimSpace(j.Crontab) != "" {
				fmt.Fprintf(os.Stderr, "warning: job %q has crontab but autonomous-run=false, ignored\n", j.Name)
			}
			continue
		}

		if len(strings.Fields(j.Crontab)) != 5 {
			return nil, fmt.Errorf("cron.yaml: job %q crontab must have 5 fields", j.Name)
		}

		line := fmt.Sprintf("%s /bin/bash %s job %s%s >> %s 2>&1",
			j.Crontab, script, j.Name, argsSuffix(j.Args), logFile)
		entries = append(entries, cronEntry{Name: j.Name, Line: line})
	}
	return entries, nil
}

func buildEntriesBlock(entries []cronEntry) string {
	var b strings.Builder
	for _, e := range entries {
		b.WriteString(jobBlockBegin(e.Name))
		b.WriteString("\n")
		b.WriteString(e.Line)
		b.WriteString("\n")
		b.WriteString(jobBlockEnd(e.Name))
		b.WriteString("\n\n")
	}
	return b.String()
}

func cronInstall() error {
	block, err := buildCronBlock()
	if err != nil {
		return err
	}

	existing, err := readCrontab()
	if err != nil {
		return err
	}
	if err := ensureLogDir(); err != nil {
		return err
	}
	return writeCrontab(appendCronBlock(removeAllCronBlocks(existing), block))
}

func cronUninstall() error {
	existing, err := readCrontab()
	if err != nil {
		return err
	}
	return writeCrontab(removeAllCronBlocks(existing))
}

func cronStart(names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("usage: cron start <name> [name...]")
	}
	if err := validateJobNames(names); err != nil {
		return err
	}

	entries, err := loadCronEntries()
	if err != nil {
		return err
	}
	byName := make(map[string]cronEntry, len(entries))
	for _, e := range entries {
		byName[e.Name] = e
	}
	for _, name := range names {
		if _, ok := byName[name]; !ok {
			return fmt.Errorf("cron start: job %q is not enabled in cron.yaml", name)
		}
	}

	existing, err := readCrontab()
	if err != nil {
		return err
	}
	installed := parseInstalledJobs(existing)
	for _, name := range names {
		installed[name] = true
	}
	if err := ensureLogDir(); err != nil {
		return err
	}
	if err := writeCrontab(appendCronBlock(removeAllCronBlocks(existing), buildEntriesBlock(entriesFor(entries, installed)))); err != nil {
		return err
	}
	fmt.Printf("started cron job(s): %s\n", strings.Join(names, ", "))
	return nil
}

func cronStop(names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("usage: cron stop <name> [name...]")
	}
	if err := validateJobNames(names); err != nil {
		return err
	}

	existing, err := readCrontab()
	if err != nil {
		return err
	}
	installed := parseInstalledJobs(existing)
	for _, name := range names {
		delete(installed, name)
	}

	entries, err := loadCronEntries()
	if err != nil {
		return err
	}
	if err := writeCrontab(appendCronBlock(removeAllCronBlocks(existing), buildEntriesBlock(entriesFor(entries, installed)))); err != nil {
		return err
	}
	fmt.Printf("stopped cron job(s): %s\n", strings.Join(names, ", "))
	return nil
}

func validateJobNames(names []string) error {
	for _, name := range names {
		if name == "" {
			return fmt.Errorf("empty job name")
		}
		if _, ok := job.Get(name); !ok {
			return fmt.Errorf("job %q is not registered", name)
		}
	}
	return nil
}

func entriesFor(entries []cronEntry, installed map[string]bool) []cronEntry {
	out := make([]cronEntry, 0, len(entries))
	for _, e := range entries {
		if installed[e.Name] {
			out = append(out, e)
		}
	}
	return out
}

func ensureLogDir() error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "logs"), 0755); err != nil {
		return fmt.Errorf("create logs dir: %w", err)
	}
	return nil
}

func argsSuffix(args []string) string {
	if len(args) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(args))
	for _, a := range args {
		quoted = append(quoted, shellQuote(a))
	}
	return " " + strings.Join(quoted, " ")
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func jobBlockBegin(name string) string { return jobBeginPrefix + name + " >>>" }
func jobBlockEnd(name string) string   { return jobEndPrefix + name + " <<<" }

func parseJobBlockLine(line string) (name string, isBegin bool, ok bool) {
	if strings.HasPrefix(line, jobBeginPrefix) && strings.HasSuffix(line, " >>>") {
		return strings.TrimSuffix(strings.TrimPrefix(line, jobBeginPrefix), " >>>"), true, true
	}
	if strings.HasPrefix(line, jobEndPrefix) && strings.HasSuffix(line, " <<<") {
		return strings.TrimSuffix(strings.TrimPrefix(line, jobEndPrefix), " <<<"), false, true
	}
	return "", false, false
}

func parseInstalledJobs(s string) map[string]bool {
	installed := make(map[string]bool)
	inLegacy := false
	currentJob := ""

	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == cronBegin {
			inLegacy = true
			continue
		}
		if line == cronEnd {
			inLegacy = false
			continue
		}
		if name, isBegin, ok := parseJobBlockLine(line); ok {
			if isBegin {
				currentJob = name
				installed[name] = true
			} else {
				currentJob = ""
			}
			continue
		}
		if inLegacy || currentJob != "" {
			if name := jobNameFromLine(line); name != "" {
				installed[name] = true
			}
		}
	}
	return installed
}

func jobNameFromLine(line string) string {
	fields := strings.Fields(line)
	for i, f := range fields {
		if f == "job" && i+1 < len(fields) {
			name := fields[i+1]
			if _, ok := job.Get(name); ok {
				return name
			}
		}
	}
	return ""
}

func readCrontab() (string, error) {
	out, err := exec.Command("crontab", "-l").CombinedOutput()
	if err == nil {
		return string(out), nil
	}
	if strings.Contains(strings.ToLower(string(out)), "no crontab") {
		return "", nil
	}
	return "", fmt.Errorf("read crontab: %w (%s)", err, strings.TrimSpace(string(out)))
}

func writeCrontab(content string) error {
	tmp, err := os.CreateTemp("", "marketing-cron-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	cmd := exec.Command("crontab", tmp.Name())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func removeAllCronBlocks(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	inLegacy := false
	inJob := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == cronBegin {
			inLegacy = true
			continue
		}
		if trimmed == cronEnd {
			inLegacy = false
			continue
		}
		if _, _, ok := parseJobBlockLine(trimmed); ok {
			inJob = !inJob
			continue
		}
		if inLegacy || inJob {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func appendCronBlock(existing, block string) string {
	content := existing
	if content != "" {
		content = strings.TrimRight(content, "\n") + "\n\n"
	}
	return content + block
}
