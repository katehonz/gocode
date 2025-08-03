package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	
	"github.com/fatih/color"
)

var (
	errorColor   = color.New(color.FgRed)
	successColor = color.New(color.FgGreen)
)

type Tool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Parameters  map[string]interface{} `json:"parameters"`
	} `json:"function"`
}

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

func GetAvailableTools() []Tool {
	return []Tool{
		createFileTool(),
		runCommandTool(),
		readFileTool(),
		editFileTool(),
		searchFilesTool(),
	}
}

func createFileTool() Tool {
	return Tool{
		Type: "function",
		Function: struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			Parameters  map[string]interface{} `json:"parameters"`
		}{
			Name:        "create_file",
			Description: "Create a new file with content",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "File path",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "File content",
					},
				},
				"required": []string{"path", "content"},
			},
		},
	}
}

func runCommandTool() Tool {
	return Tool{
		Type: "function",
		Function: struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			Parameters  map[string]interface{} `json:"parameters"`
		}{
			Name:        "run_command",
			Description: "Execute a shell command",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"command": map[string]interface{}{
						"type":        "string",
						"description": "Command to execute",
					},
				},
				"required": []string{"command"},
			},
		},
	}
}

func readFileTool() Tool {
	return Tool{
		Type: "function",
		Function: struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			Parameters  map[string]interface{} `json:"parameters"`
		}{
			Name:        "read_file",
			Description: "Read contents of a file",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "File path to read",
					},
				},
				"required": []string{"path"},
			},
		},
	}
}

func editFileTool() Tool {
	return Tool{
		Type: "function",
		Function: struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			Parameters  map[string]interface{} `json:"parameters"`
		}{
			Name:        "edit_file",
			Description: "Edit existing file by replacing content",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{
						"type":        "string",
						"description": "File path",
					},
					"old_content": map[string]interface{}{
						"type":        "string",
						"description": "Content to replace",
					},
					"new_content": map[string]interface{}{
						"type":        "string",
						"description": "New content",
					},
				},
				"required": []string{"path", "old_content", "new_content"},
			},
		},
	}
}

func searchFilesTool() Tool {
	return Tool{
		Type: "function",
		Function: struct {
			Name        string                 `json:"name"`
			Description string                 `json:"description"`
			Parameters  map[string]interface{} `json:"parameters"`
		}{
			Name:        "search_files",
			Description: "Search for files with grep",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"pattern": map[string]interface{}{
						"type":        "string",
						"description": "Search pattern",
					},
					"path": map[string]interface{}{
						"type":        "string",
						"description": "Directory to search (optional)",
					},
				},
				"required": []string{"pattern"},
			},
		},
	}
}

func ExecuteToolCall(toolCall ToolCall) string {
	switch toolCall.Function.Name {
	case "create_file":
		return executeCreateFile(toolCall.Function.Arguments)
	case "run_command":
		return executeRunCommand(toolCall.Function.Arguments)
	case "read_file":
		return executeReadFile(toolCall.Function.Arguments)
	case "edit_file":
		return executeEditFile(toolCall.Function.Arguments)
	case "search_files":
		return executeSearchFiles(toolCall.Function.Arguments)
	default:
		return errorColor.Sprintf("❓ Unknown tool: %s", toolCall.Function.Name)
	}
}

func executeCreateFile(args json.RawMessage) string {
	var params struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return errorColor.Sprintf("❌ Error parsing arguments: %v", err)
	}
	
	err := os.WriteFile(params.Path, []byte(params.Content), 0644)
	if err != nil {
		return errorColor.Sprintf("❌ Error creating file: %v", err)
	}
	return successColor.Sprintf("✅ Created file: %s", params.Path)
}

func executeRunCommand(args json.RawMessage) string {
	var params struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return errorColor.Sprintf("❌ Error parsing arguments: %v", err)
	}
	
	// Safety check
	allowedCommands := []string{"ls", "pwd", "echo", "cat", "grep", "find", "go", "make", "git"}
	cmdParts := strings.Fields(params.Command)
	if len(cmdParts) == 0 {
		return errorColor.Sprint("❌ Empty command")
	}
	
	allowed := false
	for _, cmd := range allowedCommands {
		if cmdParts[0] == cmd {
			allowed = true
			break
		}
	}
	
	if !allowed {
		return errorColor.Sprintf("🚫 Command '%s' not allowed for safety", cmdParts[0])
	}
	
	cmd := exec.Command("sh", "-c", params.Command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errorColor.Sprintf("❌ Command failed: %v\n%s", err, string(output))
	}
	return string(output)
}

func executeReadFile(args json.RawMessage) string {
	var params struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return errorColor.Sprintf("❌ Error parsing arguments: %v", err)
	}
	
	content, err := os.ReadFile(params.Path)
	if err != nil {
		return errorColor.Sprintf("❌ Error reading file: %v", err)
	}
	return string(content)
}

func executeEditFile(args json.RawMessage) string {
	var params struct {
		Path       string `json:"path"`
		OldContent string `json:"old_content"`
		NewContent string `json:"new_content"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return errorColor.Sprintf("❌ Error parsing arguments: %v", err)
	}
	
	content, err := os.ReadFile(params.Path)
	if err != nil {
		return errorColor.Sprintf("❌ Error reading file: %v", err)
	}
	
	newContent := strings.Replace(string(content), params.OldContent, params.NewContent, -1)
	err = os.WriteFile(params.Path, []byte(newContent), 0644)
	if err != nil {
		return errorColor.Sprintf("❌ Error writing file: %v", err)
	}
	
	return successColor.Sprintf("✏️ Updated file: %s", params.Path)
}

func executeSearchFiles(args json.RawMessage) string {
	var params struct {
		Pattern string `json:"pattern"`
		Path    string `json:"path"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return errorColor.Sprintf("❌ Error parsing arguments: %v", err)
	}
	
	path := params.Path
	if path == "" {
		path = "."
	}
	
	cmd := exec.Command("grep", "-r", "-n", params.Pattern, path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) == 0 {
			return fmt.Sprintf("🔍 No matches found for '%s'", params.Pattern)
		}
		return errorColor.Sprintf("❌ Search failed: %v", err)
	}
	return string(output)
}