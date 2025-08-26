package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/ZethicTech/micro-influencer-manager/internal/config"
)

// Client wraps calls to llama.cpp CLI.
type Client struct {
	cfg *config.Config
}

func NewClient(cfg *config.Config) *Client {
	return &Client{cfg: cfg}
}

type GenerateParams struct {
	Prompt      string  `json:"prompt"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	TopP        float64 `json:"top_p"`
	TopK        int     `json:"top_k"`
	System      string  `json:"system"`
}

type GenerateResult struct {
	Text string `json:"text"`
}

// Generate runs llama-cli with provided params. Uses ctx for timeout/cancel.
func (c *Client) Generate(ctx context.Context, p GenerateParams) (GenerateResult, error) {
	if p.MaxTokens == 0 {
		p.MaxTokens = c.cfg.LLM.MaxTokens
	}
	if p.Temperature == 0 {
		p.Temperature = c.cfg.LLM.Temperature
	}
	if p.TopP == 0 {
		p.TopP = c.cfg.LLM.TopP
	}
	if p.TopK == 0 {
		p.TopK = c.cfg.LLM.TopK
	}
	if p.System == "" {
		p.System = c.cfg.LLM.SystemPrompt
	}

	args := []string{
		"-m", c.cfg.LLM.ModelPath,
		"--threads", fmt.Sprintf("%d", c.cfg.LLM.Threads),
		"--n-gpu-layers", fmt.Sprintf("%d", c.cfg.LLM.GPULayers),
		"--n-predict", fmt.Sprintf("%d", p.MaxTokens),
		"--temp", fmt.Sprintf("%g", p.Temperature),
		"--top-p", fmt.Sprintf("%g", p.TopP),
		"--top-k", fmt.Sprintf("%d", p.TopK),
		"--no-warmup",
	}
	fullPrompt := p.Prompt
	if strings.TrimSpace(p.System) != "" {
		fullPrompt = fmt.Sprintf("%s\n\n%s", p.System, p.Prompt)
	}
	args = append(args, "--prompt", fullPrompt)

	cmd := exec.CommandContext(ctx, c.cfg.LLM.CLIPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return GenerateResult{}, err
	}

	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()

	timeout := time.Duration(c.cfg.LLM.TimeoutSec) * time.Second
	select {
	case err := <-waitCh:
		if err != nil {
			return GenerateResult{}, fmt.Errorf("llama-cli error: %w, stderr: %s", err, strings.TrimSpace(stderr.String()))
		}
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return GenerateResult{}, errors.New("llama-cli timed out")
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		return GenerateResult{}, ctx.Err()
	}

	// llama-cli prints a lot of logs; try to extract the generated text by finding the first line that mirrors the prompt and reading after it.
	out := stdout.String()
	text := extractModelText(out)
	return GenerateResult{Text: text}, nil
}

func extractModelText(out string) string {
	lines := strings.Split(out, "\n")
	// Find last blank line and take what follows as the model output heuristic
	lastBlank := -1
	for i, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			lastBlank = i
		}
	}
	if lastBlank >= 0 && lastBlank+1 < len(lines) {
		return strings.TrimSpace(strings.Join(lines[lastBlank+1:], "\n"))
	}
	return strings.TrimSpace(out)
}

// Convenience helpers for tool-specific prompts
func (c *Client) GenerateJSONMap(ctx context.Context, p GenerateParams, schemaHint string) (map[string]any, error) {
	p.Prompt = p.Prompt + "\n\nRespond ONLY with minified JSON matching: " + schemaHint
	res, err := c.Generate(ctx, p)
	if err != nil {
		return nil, err
	}
	var v map[string]any
	decErr := json.Unmarshal([]byte(res.Text), &v)
	if decErr != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w; raw: %s", decErr, res.Text)
	}
	return v, nil
}
