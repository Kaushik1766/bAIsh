package logging

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type Event struct {
	Action   string `json:"action"`
	Input    string `json:"input"`
	Output   string `json:"output"`
	Executed bool   `json:"executed"`
	Status   string `json:"status"`
	Risk     string `json:"risk,omitempty"`
}

type Audit struct {
	path string
}

func NewAudit(path string) *Audit {
	return &Audit{path: path}
}

func (a *Audit) Record(event Event) {
	if a.path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(a.path), 0o755)

	file, err := os.OpenFile(a.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()

	payload := map[string]any{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"action":    event.Action,
		"input":     redactSecrets(event.Input),
		"output":    redactSecrets(event.Output),
		"executed":  event.Executed,
		"status":    event.Status,
		"risk":      event.Risk,
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = file.Write(append(encoded, '\n'))
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(api[_-]?key|token|password|passwd|secret)\s*=\s*[^\s]+`),
	regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._-]+`),
}

func redactSecrets(value string) string {
	out := value
	for _, pattern := range secretPatterns {
		out = pattern.ReplaceAllString(out, "$1=<redacted>")
	}
	return out
}
