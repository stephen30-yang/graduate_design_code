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
	cronBegin = "# >>> marketing-cli jobs >>>"
	cronEnd   = "# <<< marketing-cli jobs <<<"
)

// Cron 处理 crontab 配置块：print / install / uninstall。
func Cron(action string) error {
	switch action {
	case "print":
		return cronPrint()
	case "install":
		return cronInstall()
	case "uninstall":
		return cronUninstall()
	default:
		return fmt.Errorf("usage: cron <print|install|uninstall>")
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
	cfg, err := load_config.LoadCron()
	if err != nil {
		return "", err
	}

	root, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working dir: %w", err)
	}
	script := shellQuote(filepath.Join(root, "script", "cli.sh"))
	logFile := shellQuote(filepath.Join(root, "logs", "cron.log"))

	seen := make(map[string]bool)
	var lines []string
	for _, j := range cfg.Jobs {
		if j.Name == "" {
			return "", fmt.Errorf("cron.yaml: job name is empty")
		}
		if seen[j.Name] {
			return "", fmt.Errorf("cron.yaml: duplicate job %q", j.Name)
		}
		seen[j.Name] = true

		if _, ok := job.Get(j.Name); !ok {
			return "", fmt.Errorf("cron.yaml: job %q is not registered", j.Name)
		}

		if !j.AutonomousRun {
			if strings.TrimSpace(j.Crontab) != "" {
				fmt.Fprintf(os.Stderr, "warning: job %q has crontab but autonomous-run=false, ignored\n", j.Name)
			}
			continue
		}

		if len(strings.Fields(j.Crontab)) != 5 {
			return "", fmt.Errorf("cron.yaml: job %q crontab must have 5 fields", j.Name)
		}

		lines = append(lines, fmt.Sprintf("%s %s job %s%s >> %s 2>&1",
			j.Crontab, script, j.Name, argsSuffix(j.Args), logFile))
	}

	var b strings.Builder
	b.WriteString(cronBegin + "\n")
	for _, line := range lines {
		b.WriteString(line + "\n")
	}
	b.WriteString(cronEnd + "\n")
	return b.String(), nil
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

func cronInstall() error {
	block, err := buildCronBlock()
	if err != nil {
		return err
	}

	existing, err := readCrontab()
	if err != nil {
		return err
	}
	cleaned := removeCronBlock(existing)

	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "logs"), 0755); err != nil {
		return fmt.Errorf("create logs dir: %w", err)
	}

	content := cleaned
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if content != "" {
		content += "\n"
	}
	content += block
	return writeCrontab(content)
}

func cronUninstall() error {
	existing, err := readCrontab()
	if err != nil {
		return err
	}
	return writeCrontab(removeCronBlock(existing))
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

func removeCronBlock(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == cronBegin {
			inBlock = true
			continue
		}
		if trimmed == cronEnd {
			inBlock = false
			continue
		}
		if !inBlock {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
