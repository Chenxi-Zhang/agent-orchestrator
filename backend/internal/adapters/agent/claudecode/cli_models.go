package claudecode

import (
	"bufio"
	"context"
	"encoding/json"
	"strings"

	"github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/processenv"
	"github.com/aoagents/agent-orchestrator/backend/internal/errors"
	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
	aoprocess "github.com/aoagents/agent-orchestrator/backend/internal/process"
)

func readClaudeModels(ctx context.Context, binary, workingDir string, env map[string]string) ([]ports.AgentModelInfo, error) {
	cmd := aoprocess.CommandContext(ctx, binary, "--print", "--output-format", "stream-json", "--verbose", "--input-format", "stream-json",
		"--mcp-config", `{"mcpServers":{}}`, "--strict-mcp-config", "--settings", `{"disableAllHooks":true}`, "--no-session-persistence", "--tools", "")
	aoprocess.ConfigureTreeCancellation(cmd)
	cmd.Dir = workingDir
	cmd.Env = append(processenv.Merge(env), "ENABLE_CLAUDEAI_MCP_SERVERS=false", "CLAUDE_CODE_AUTO_CONNECT_IDE=0")
	cmd.Stdin = strings.NewReader(`{"type":"control_request","request_id":"ao-models","request":{"subtype":"initialize"}}` + "\n")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, errors.Errorf("start Claude Code: %w", err)
	}
	defer func() { _ = cmd.Cancel(); _ = cmd.Wait() }()
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(nil, 4<<20)
	for scanner.Scan() {
		var line struct {
			Type     string `json:"type"`
			Response struct {
				ID       string `json:"request_id"`
				Subtype  string `json:"subtype"`
				Response struct {
					Models []struct {
						Value          string   `json:"value"`
						Resolved       string   `json:"resolvedModel"`
						Label          string   `json:"displayName"`
						Efforts        []string `json:"supportedEffortLevels"`
						SupportsEffort *bool    `json:"supportsEffort"`
						Fast           bool     `json:"supportsFastMode"`
					} `json:"models"`
				} `json:"response"`
			} `json:"response"`
		}
		if json.Unmarshal(scanner.Bytes(), &line) != nil || line.Type != "control_response" || line.Response.ID != "ao-models" || line.Response.Subtype != "success" {
			continue
		}
		models := make([]ports.AgentModelInfo, 0, len(line.Response.Response.Models))
		for _, m := range line.Response.Response.Models {
			id := strings.TrimSpace(m.Value)
			if id == "" {
				continue
			}
			if id == "default" {
				id = strings.TrimSpace(m.Resolved)
				if id == "" {
					continue
				}
			}
			if m.SupportsEffort != nil && !*m.SupportsEffort {
				m.Efforts = []string{}
			}
			models = append(models, ports.AgentModelInfo{ID: id, Label: m.Label, Efforts: m.Efforts, SupportsFast: m.Fast, IsDefault: m.Value == "default"})
		}
		if len(models) > 0 {
			return models, nil
		}
		break
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, errors.New("Claude Code did not return a model list")
}
