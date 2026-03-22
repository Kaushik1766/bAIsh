package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"baish/internal/ai"
	"baish/internal/config"
	"baish/internal/logging"
	"baish/internal/ollama"
	"baish/internal/runner"
	"baish/internal/safety"
	"baish/internal/shell"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fatal(err)
	}

	ollamaClient := ollama.NewClient(cfg.OllamaHost, cfg.Timeout)
	service := ai.NewService(ollamaClient, cfg.Model)
	policy := safety.NewPolicy(cfg.SafetyMode)
	audit := logging.NewAudit(cfg.AuditLogPath)
	run := runner.NewRunner(audit)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	ctx := context.Background()
	cmd := os.Args[1]
	switch cmd {
	case "doctor":
		err = handleDoctor(ctx, cfg, ollamaClient)
	case "init":
		err = handleInit(os.Args[2:])
	case "generate":
		err = handleGenerate(ctx, os.Args[2:], service, policy, run, audit)
	case "correct":
		err = handleCorrect(ctx, os.Args[2:], service)
	case "complete":
		err = handleComplete(ctx, os.Args[2:], service)
	case "help", "-h", "--help":
		printUsage()
		return
	default:
		err = fmt.Errorf("unknown command: %s", cmd)
	}

	if err != nil {
		fatal(err)
	}
}

func handleDoctor(ctx context.Context, cfg config.Config, client *ollama.Client) error {
	if err := client.Health(ctx); err != nil {
		return fmt.Errorf("ollama is not reachable at %s: %w", cfg.OllamaHost, err)
	}

	hasModel, err := client.HasModel(ctx, cfg.Model)
	if err != nil {
		return err
	}
	if !hasModel {
		return fmt.Errorf("model %q not found, run: ollama pull %s", cfg.Model, cfg.Model)
	}

	fmt.Printf("ok: ollama reachable at %s\n", cfg.OllamaHost)
	fmt.Printf("ok: model available: %s\n", cfg.Model)
	fmt.Printf("ok: safety mode: %s\n", cfg.SafetyMode)
	return nil
}

func handleInit(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: baish init <bash|zsh>")
	}

	switch args[0] {
	case "bash":
		fmt.Print(shell.BashInitScript("baish"))
		return nil
	case "zsh":
		fmt.Print(shell.ZshInitScript("baish"))
		return nil
	default:
		return fmt.Errorf("unsupported shell: %s", args[0])
	}
}

func handleGenerate(ctx context.Context, args []string, service *ai.Service, policy *safety.Policy, run *runner.Runner, audit *logging.Audit) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	printOnly := fs.Bool("print-only", false, "Print command only, do not prompt to run")
	yes := fs.Bool("yes", false, "Auto-approve run prompt")
	force := fs.Bool("force", false, "Allow high-risk command execution after confirmation")
	if err := fs.Parse(args); err != nil {
		return err
	}

	description := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if description == "" {
		return errors.New("usage: baish generate [--print-only] [--yes] [--force] <description>")
	}

	command, err := service.Generate(ctx, description)
	if err != nil {
		return err
	}

	evaluation := policy.Evaluate(command)
	if evaluation.Blocked {
		audit.Record(logging.Event{Action: "generate", Input: description, Output: command, Executed: false, Status: "blocked", Risk: string(evaluation.Level)})
		return fmt.Errorf("blocked by safety policy: %s", strings.Join(evaluation.Reasons, "; "))
	}

	fmt.Printf("%s\n", command)
	if *printOnly || !isInteractive() {
		audit.Record(logging.Event{Action: "generate", Input: description, Output: command, Executed: false, Status: "suggested", Risk: string(evaluation.Level)})
		return nil
	}

	if evaluation.Level == safety.RiskHigh && !*force {
		return fmt.Errorf("high-risk command detected (%s). re-run with --force to allow prompt", strings.Join(evaluation.Reasons, "; "))
	}

	executed, err := run.ConfirmAndRun(command, *yes)
	status := "cancelled"
	if err != nil {
		status = "error"
	} else if executed {
		status = "executed"
	}
	audit.Record(logging.Event{Action: "generate", Input: description, Output: command, Executed: executed, Status: status, Risk: string(evaluation.Level)})
	return err
}

func handleCorrect(ctx context.Context, args []string, service *ai.Service) error {
	fs := flag.NewFlagSet("correct", flag.ContinueOnError)
	line := fs.String("line", "", "Current command line")
	if err := fs.Parse(args); err != nil {
		return err
	}

	value := strings.TrimSpace(*line)
	if value == "" {
		value = strings.TrimSpace(strings.Join(fs.Args(), " "))
	}
	if value == "" {
		return errors.New("usage: baish correct --line '<command>'")
	}

	corrected, err := service.Correct(ctx, value)
	if err != nil {
		return err
	}
	fmt.Print(corrected)
	return nil
}

func handleComplete(ctx context.Context, args []string, service *ai.Service) error {
	fs := flag.NewFlagSet("complete", flag.ContinueOnError)
	line := fs.String("line", "", "Current command line")
	if err := fs.Parse(args); err != nil {
		return err
	}

	value := strings.TrimSpace(*line)
	if value == "" {
		value = strings.TrimSpace(strings.Join(fs.Args(), " "))
	}
	if value == "" {
		return nil
	}

	completed, err := service.Complete(ctx, value)
	if err != nil {
		return nil
	}
	fmt.Print(completed)
	return nil
}

func isInteractive() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func printUsage() {
	fmt.Print(`bAIsh - AI shell assistant

Usage:
  baish doctor
	baish init <bash|zsh>
  baish generate [--print-only] [--yes] [--force] <description>
  baish correct --line "<command>"
  baish complete --line "<partial command>"

Environment:
  BAISH_MODEL         default: tinyllama
  BAISH_OLLAMA_HOST   default: http://127.0.0.1:11434
  BAISH_TIMEOUT_MS    default: 2500
  BAISH_SAFETY_MODE   strict|permissive (default: strict)
  BAISH_AUDIT_LOG     default: ~/.baish/audit.log
`)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	if runtime.GOOS == "windows" {
		os.Exit(1)
	}
	os.Exit(1)
}
