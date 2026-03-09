// Package executor provides a shell command execution tool for the Eino ADK Agent.
// The SKILL.md instructions reference Python scripts by absolute path;
// the Agent uses this tool to run those scripts and capture their output.
package executor

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ExecuteParams 是 execute 工具的输入参数
type ExecuteParams struct {
	Command string `json:"command" jsonschema:"required,description=The shell command to execute (e.g. 'python3 /abs/path/scripts/fetch.py --start 2024-10-01')"`
}

// NewExecuteTool 创建一个 shell 命令执行工具，注册到 Eino Agent。
// Agent 读取 SKILL.md 后，通过该工具运行指令中指定的 Python 脚本。
func NewExecuteTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"execute",
		"Execute a shell command (e.g. a Python script) and return its stdout/stderr output. "+
			"Use this tool to run the scripts referenced in skill instructions. "+
			"Always use absolute paths for script files.",
		executeFunc,
	)
}

func executeFunc(_ context.Context, params *ExecuteParams) (string, error) {
	if params.Command == "" {
		return "", fmt.Errorf("command is required")
	}

	// 安全限制：只允许运行 python3 脚本
	trimmed := strings.TrimSpace(params.Command)
	if !strings.HasPrefix(trimmed, "python3 ") && !strings.HasPrefix(trimmed, "python ") {
		return "", fmt.Errorf("only python3 commands are allowed in this demo (got: %q)", trimmed)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	parts := strings.Fields(trimmed)
	cmd   := exec.CommandContext(ctx, parts[0], parts[1:]...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	errOut := strings.TrimSpace(stderr.String())

	if err != nil {
		return fmt.Sprintf("STDERR: %s\nERROR: %v", errOut, err), nil
	}
	if errOut != "" {
		return fmt.Sprintf("%s\nSTDERR: %s", out, errOut), nil
	}
	return out, nil
}

// BindTools 将 execute 工具绑定到 ChatModel（用于在 Agent 外独立测试）
func BindTools(m interface{ BindTools([]*schema.ToolInfo) error }, t tool.InvokableTool) error {
	info, err := t.Info(context.Background())
	if err != nil {
		return err
	}
	return m.BindTools([]*schema.ToolInfo{info})
}
