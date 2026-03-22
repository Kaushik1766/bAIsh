package ai

import "testing"

func TestNormalizeCommand_StripsCodeFence(t *testing.T) {
	input := "```bash\nls -la\n```"
	got, err := normalizeCommand(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ls -la" {
		t.Fatalf("expected ls -la, got %q", got)
	}
}

func TestNormalizeCommand_PicksFirstNonEmptyLine(t *testing.T) {
	input := "\n\n$ grep -R main .\nsecond line"
	got, err := normalizeCommand(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "grep -R main ." {
		t.Fatalf("expected command, got %q", got)
	}
}

func TestNormalizeCommand_EmptyFails(t *testing.T) {
	_, err := normalizeCommand("   ")
	if err == nil {
		t.Fatal("expected error for empty response")
	}
}
