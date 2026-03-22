package safety

import "testing"

func TestPolicy_BlocksDangerousDelete(t *testing.T) {
	policy := NewPolicy("strict")
	evaluation := policy.Evaluate("rm -rf /tmp/test")
	if !evaluation.Blocked {
		t.Fatal("expected command to be blocked")
	}
}

func TestPolicy_HighRiskForSudo(t *testing.T) {
	policy := NewPolicy("strict")
	evaluation := policy.Evaluate("sudo systemctl restart nginx")
	if evaluation.Blocked {
		t.Fatal("did not expect blocked")
	}
	if evaluation.Level != RiskHigh {
		t.Fatalf("expected high risk, got %s", evaluation.Level)
	}
}

func TestPolicy_LowRiskSimple(t *testing.T) {
	policy := NewPolicy("strict")
	evaluation := policy.Evaluate("ls -la")
	if evaluation.Blocked {
		t.Fatal("did not expect blocked")
	}
	if evaluation.Level != RiskLow {
		t.Fatalf("expected low risk, got %s", evaluation.Level)
	}
}
