package safety

import (
	"regexp"
	"strings"
)

type RiskLevel string

const (
	RiskLow     RiskLevel = "low"
	RiskMedium  RiskLevel = "medium"
	RiskHigh    RiskLevel = "high"
	RiskBlocked RiskLevel = "blocked"
)

type Evaluation struct {
	Level   RiskLevel
	Reasons []string
	Blocked bool
}

type Policy struct {
	mode            string
	blockedPatterns []rule
	highPatterns    []rule
	mediumPatterns  []rule
}

type rule struct {
	reason  string
	pattern *regexp.Regexp
}

func NewPolicy(mode string) *Policy {
	return &Policy{
		mode: strings.ToLower(strings.TrimSpace(mode)),
		blockedPatterns: []rule{
			{reason: "destructive delete", pattern: regexp.MustCompile(`(?i)\brm\s+-rf\b`)},
			{reason: "disk overwrite", pattern: regexp.MustCompile(`(?i)\bdd\s+if=`)},
			{reason: "download and execute", pattern: regexp.MustCompile(`(?i)(curl|wget)[^\n|]*\|\s*(sh|bash)`)},
			{reason: "filesystem formatting", pattern: regexp.MustCompile(`(?i)\bmkfs\.`)},
			{reason: "fork bomb", pattern: regexp.MustCompile(`:\s*\(\s*\)\s*\{\s*:\s*\|\s*:\s*&\s*\}\s*;\s*:`)},
		},
		highPatterns: []rule{
			{reason: "privileged command", pattern: regexp.MustCompile(`(?i)^\s*sudo\b`)},
			{reason: "kill force", pattern: regexp.MustCompile(`(?i)\bkill\s+-9\b`)},
			{reason: "recursive permission change", pattern: regexp.MustCompile(`(?i)\bchmod\s+-R\b`)},
			{reason: "recursive ownership change", pattern: regexp.MustCompile(`(?i)\bchown\s+-R\b`)},
		},
		mediumPatterns: []rule{
			{reason: "multiple command chaining", pattern: regexp.MustCompile(`[;&]{1,2}`)},
			{reason: "shell redirection", pattern: regexp.MustCompile(`\s[>]{1,2}\s*`)},
		},
	}
}

func (p *Policy) Evaluate(command string) Evaluation {
	value := strings.TrimSpace(command)
	if value == "" {
		return Evaluation{Level: RiskBlocked, Blocked: true, Reasons: []string{"empty command"}}
	}

	for _, current := range p.blockedPatterns {
		if current.pattern.MatchString(value) {
			return Evaluation{Level: RiskBlocked, Blocked: true, Reasons: []string{current.reason}}
		}
	}

	reasons := make([]string, 0)
	level := RiskLow

	for _, current := range p.highPatterns {
		if current.pattern.MatchString(value) {
			reasons = append(reasons, current.reason)
			level = RiskHigh
		}
	}
	if level != RiskHigh {
		for _, current := range p.mediumPatterns {
			if current.pattern.MatchString(value) {
				reasons = append(reasons, current.reason)
				if level == RiskLow {
					level = RiskMedium
				}
			}
		}
	}

	if p.mode == "permissive" && level == RiskHigh {
		level = RiskMedium
	}

	return Evaluation{Level: level, Blocked: false, Reasons: reasons}
}
