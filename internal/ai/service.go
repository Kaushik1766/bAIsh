package ai

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"baish/internal/ollama"
)

type Service struct {
	client *ollama.Client
	model  string
}

func NewService(client *ollama.Client, model string) *Service {
	return &Service{client: client, model: model}
}

func (s *Service) Generate(ctx context.Context, description string) (string, error) {
	response, err := s.client.Generate(ctx, s.model, generationPrompt(description))
	if err != nil {
		return "", err
	}
	return normalizeCommand(response)
}

func (s *Service) Correct(ctx context.Context, line string) (string, error) {
	response, err := s.client.Generate(ctx, s.model, correctionPrompt(line))
	if err != nil {
		return "", err
	}
	return normalizeCommand(response)
}

func (s *Service) Complete(ctx context.Context, line string) (string, error) {
	response, err := s.client.Generate(ctx, s.model, completionPrompt(line))
	if err != nil {
		return "", err
	}
	return normalizeCommand(response)
}

var codeFencePattern = regexp.MustCompile("(?s)```(?:bash|sh)?\\n?(.*?)```")

func normalizeCommand(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("model returned empty response")
	}

	if match := codeFencePattern.FindStringSubmatch(trimmed); len(match) > 1 {
		trimmed = strings.TrimSpace(match[1])
	}

	trimmed = strings.Trim(trimmed, "`")
	trimmed = strings.TrimSpace(trimmed)
	lines := strings.Split(trimmed, "\n")
	for _, line := range lines {
		candidate := strings.TrimSpace(line)
		candidate = strings.TrimPrefix(candidate, "$ ")
		candidate = strings.TrimPrefix(candidate, "$")
		if candidate != "" {
			candidate = strings.ReplaceAll(candidate, "\r", "")
			if strings.Contains(candidate, "\n") {
				candidate = strings.Split(candidate, "\n")[0]
			}
			return strings.TrimSpace(candidate), nil
		}
	}

	return "", errors.New("no command found in response")
}
