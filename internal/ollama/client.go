package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type Client struct {
	host       string
	httpClient *http.Client
}

func NewClient(host string, timeout time.Duration) *Client {
	return &Client{
		host: strings.TrimRight(host, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type generateRequest struct {
	Model   string         `json:"model"`
	Prompt  string         `json:"prompt"`
	Stream  bool           `json:"stream"`
	Options map[string]any `json:"options,omitempty"`
}

type generateResponse struct {
	Response string `json:"response"`
}

func (c *Client) Generate(ctx context.Context, model, prompt string) (string, error) {
	response, err := c.generateHTTP(ctx, model, prompt)
	if err == nil {
		return response, nil
	}

	if c.isWSL() {
		return c.generateCLI(ctx, model, prompt)
	}

	return "", err
}

func (c *Client) generateHTTP(ctx context.Context, model, prompt string) (string, error) {
	request := generateRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
		Options: map[string]any{
			"temperature": 0.1,
			"num_predict": 96,
		},
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host+"/api/generate", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpRequest.Header.Set("Content-Type", "application/json")

	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return "", err
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode >= 400 {
		return "", fmt.Errorf("ollama error: status %d", httpResponse.StatusCode)
	}

	var response generateResponse
	if err := json.NewDecoder(httpResponse.Body).Decode(&response); err != nil {
		return "", err
	}

	return response.Response, nil
}

func (c *Client) Health(ctx context.Context) error {
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, c.host+"/api/tags", nil)
	if err != nil {
		return err
	}
	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		if c.isWSL() {
			if cliErr := c.healthCLI(ctx); cliErr == nil {
				return nil
			}
		}
		return err
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode >= 400 {
		if c.isWSL() {
			if cliErr := c.healthCLI(ctx); cliErr == nil {
				return nil
			}
		}
		return fmt.Errorf("status %d", httpResponse.StatusCode)
	}
	return nil
}

type tagsResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

func (c *Client) HasModel(ctx context.Context, model string) (bool, error) {
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, c.host+"/api/tags", nil)
	if err != nil {
		return false, err
	}
	httpResponse, err := c.httpClient.Do(httpRequest)
	if err != nil {
		if c.isWSL() {
			return c.hasModelCLI(ctx, model)
		}
		return false, err
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode >= 400 {
		if c.isWSL() {
			return c.hasModelCLI(ctx, model)
		}
		return false, fmt.Errorf("status %d", httpResponse.StatusCode)
	}

	var response tagsResponse
	if err := json.NewDecoder(httpResponse.Body).Decode(&response); err != nil {
		return false, err
	}

	needle := strings.ToLower(strings.TrimSpace(model))
	for _, current := range response.Models {
		name := strings.ToLower(current.Name)
		if name == needle || strings.HasPrefix(name, needle+":") {
			return true, nil
		}
	}

	if c.isWSL() {
		return c.hasModelCLI(ctx, model)
	}

	return false, nil
}

func (c *Client) generateCLI(ctx context.Context, model, prompt string) (string, error) {
	binary, err := c.findCLI()
	if err != nil {
		return "", err
	}

	command := exec.CommandContext(ctx, binary, "run", model, prompt)
	output, err := command.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func (c *Client) healthCLI(ctx context.Context) error {
	binary, err := c.findCLI()
	if err != nil {
		return err
	}
	command := exec.CommandContext(ctx, binary, "list")
	if err := command.Run(); err != nil {
		return err
	}
	return nil
}

func (c *Client) hasModelCLI(ctx context.Context, model string) (bool, error) {
	binary, err := c.findCLI()
	if err != nil {
		return false, err
	}

	command := exec.CommandContext(ctx, binary, "list")
	output, err := command.Output()
	if err != nil {
		return false, err
	}

	needle := strings.ToLower(strings.TrimSpace(model))
	for _, line := range strings.Split(string(output), "\n") {
		value := strings.ToLower(strings.TrimSpace(line))
		if value == "" || strings.HasPrefix(value, "name") {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		if name == needle || strings.HasPrefix(name, needle+":") {
			return true, nil
		}
	}

	return false, nil
}

func (c *Client) findCLI() (string, error) {
	if path, err := exec.LookPath("ollama"); err == nil {
		return path, nil
	}
	if path, err := exec.LookPath("ollama.exe"); err == nil {
		return path, nil
	}
	return "", errors.New("ollama CLI not found (looked for ollama and ollama.exe)")
}

func (c *Client) isWSL() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	content, err := os.ReadFile("/proc/version")
	if err != nil {
		return false
	}
	value := strings.ToLower(string(content))
	return strings.Contains(value, "microsoft") || strings.Contains(value, "wsl")
}
