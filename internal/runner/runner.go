package runner

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"baish/internal/logging"
)

type Runner struct {
	audit *logging.Audit
}

func NewRunner(audit *logging.Audit) *Runner {
	return &Runner{audit: audit}
}

func (r *Runner) ConfirmAndRun(command string, autoApprove bool) (bool, error) {
	if runtime.GOOS != "linux" {
		return false, fmt.Errorf("execution is supported on Linux only")
	}

	if !autoApprove {
		ok, err := promptConfirm(command)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}

	cmd := exec.Command("/bin/bash", "-lc", command)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		return false, err
	}
	return true, nil
}

func promptConfirm(command string) (bool, error) {
	fmt.Printf("Run command? [y/N]: %s\n", command)
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	value := strings.ToLower(strings.TrimSpace(response))
	return value == "y" || value == "yes", nil
}
