package ai

import "fmt"

func generationPrompt(description string) string {
	return fmt.Sprintf(`You are a Linux shell command assistant.
Convert the user request into exactly one safe shell command.
Rules:
- Return exactly one command, no markdown, no explanation.
- Do not wrap with backticks.
- Prefer common Linux tools and POSIX shell syntax.
- If destructive actions are implied, still output command, safety is handled outside.
User request: %s`, description)
}

func correctionPrompt(line string) string {
	return fmt.Sprintf(`You are a Linux shell command corrector.
Fix typos or invalid flags in the command while preserving user intent.
Rules:
- Return exactly one full corrected command.
- No markdown, no explanation, no backticks.
- If command already looks valid, return it unchanged.
Input command: %s`, line)
}

func completionPrompt(line string) string {
	return fmt.Sprintf(`You are a Linux shell completion assistant.
Complete or correct the partial command into one likely full command.
Rules:
- Return exactly one full command.
- No markdown, no explanation, no backticks.
- Keep close to the existing command intent.
Partial command: %s`, line)
}
