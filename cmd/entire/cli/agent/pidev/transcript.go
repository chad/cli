package pidev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/entireio/cli/cmd/entire/cli/agent"
)

// countLines counts the number of non-empty lines in JSONL data.
func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	count := 0
	for _, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			count++
		}
	}
	return count
}

// ExtractModifiedFiles extracts files modified by tool calls from pi JSONL transcript data.
func ExtractModifiedFiles(data []byte) []string {
	fileSet := make(map[string]bool)
	var files []string

	for _, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		var entry piSessionEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if entry.Type != "message" || len(entry.Message) == 0 {
			continue
		}

		var msg piMessage
		if err := json.Unmarshal(entry.Message, &msg); err != nil {
			continue
		}

		// Look for toolResult messages for write/edit tools
		if msg.Role == "toolResult" {
			isModifyTool := false
			for _, name := range FileModificationTools {
				if msg.ToolName == name {
					isModifyTool = true
					break
				}
			}
			if !isModifyTool {
				continue
			}

			// Extract file path from details
			file := extractFilePathFromDetails(msg.Details)
			if file != "" && !fileSet[file] {
				fileSet[file] = true
				files = append(files, file)
			}
			continue
		}

		// Also look for assistant messages with tool calls
		if msg.Role == "assistant" {
			extractFilesFromAssistantContent(msg.Content, fileSet, &files)
		}
	}

	return files
}

// extractFilePathFromDetails extracts a file path from tool result details.
func extractFilePathFromDetails(details json.RawMessage) string {
	if len(details) == 0 {
		return ""
	}

	var d map[string]interface{}
	if err := json.Unmarshal(details, &d); err != nil {
		return ""
	}

	// Try common field names for file paths
	for _, key := range []string{"path", "file_path", "filePath"} {
		if v, ok := d[key].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// extractFilesFromAssistantContent extracts file paths from assistant message content blocks.
func extractFilesFromAssistantContent(content json.RawMessage, fileSet map[string]bool, files *[]string) {
	if len(content) == 0 {
		return
	}

	var blocks []piToolCall
	if err := json.Unmarshal(content, &blocks); err != nil {
		return
	}

	for _, block := range blocks {
		if block.Type != "toolCall" {
			continue
		}

		isModifyTool := false
		for _, name := range FileModificationTools {
			if block.Name == name {
				isModifyTool = true
				break
			}
		}
		if !isModifyTool {
			continue
		}

		// Extract file path from arguments
		for _, key := range []string{"path", "file_path", "filePath"} {
			if v, ok := block.Arguments[key].(string); ok && v != "" {
				if !fileSet[v] {
					fileSet[v] = true
					*files = append(*files, v)
				}
				break
			}
		}
	}
}

// extractModifiedFilesFromData extracts files modified since a given line offset.
func extractModifiedFilesFromData(data []byte, startOffset int) (files []string, currentPosition int, err error) {
	lines := bytes.Split(data, []byte("\n"))

	fileSet := make(map[string]bool)
	lineNum := 0

	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		lineNum++
		if lineNum <= startOffset {
			continue
		}

		var entry piSessionEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if entry.Type != "message" || len(entry.Message) == 0 {
			continue
		}

		var msg piMessage
		if err := json.Unmarshal(entry.Message, &msg); err != nil {
			continue
		}

		if msg.Role == "toolResult" {
			isModifyTool := false
			for _, name := range FileModificationTools {
				if msg.ToolName == name {
					isModifyTool = true
					break
				}
			}
			if !isModifyTool {
				continue
			}

			file := extractFilePathFromDetails(msg.Details)
			if file != "" && !fileSet[file] {
				fileSet[file] = true
				files = append(files, file)
			}
		} else if msg.Role == "assistant" {
			extractFilesFromAssistantContent(msg.Content, fileSet, &files)
		}
	}

	return files, lineNum, nil
}

// extractPromptsFromData extracts user prompts from JSONL data starting at offset.
func extractPromptsFromData(data []byte, fromOffset int) ([]string, error) {
	lines := bytes.Split(data, []byte("\n"))

	var prompts []string
	lineNum := 0

	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		lineNum++
		if lineNum <= fromOffset {
			continue
		}

		var entry piSessionEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if entry.Type != "message" || len(entry.Message) == 0 {
			continue
		}

		var msg piMessage
		if err := json.Unmarshal(entry.Message, &msg); err != nil {
			continue
		}

		if msg.Role != "user" {
			continue
		}

		text := extractUserContent(msg.Content)
		if text != "" {
			prompts = append(prompts, text)
		}
	}

	return prompts, nil
}

// extractUserContent extracts text from user message content.
// Content can be a string or an array of content blocks.
func extractUserContent(content json.RawMessage) string {
	if len(content) == 0 {
		return ""
	}

	// Try string first
	var str string
	if err := json.Unmarshal(content, &str); err == nil {
		return str
	}

	// Try array of content blocks
	var blocks []piTextContent
	if err := json.Unmarshal(content, &blocks); err == nil {
		var texts []string
		for _, block := range blocks {
			if block.Type == "text" && block.Text != "" {
				texts = append(texts, block.Text)
			}
		}
		return strings.Join(texts, "\n")
	}

	return ""
}

// extractLastAssistantMessage finds the last assistant text in JSONL data.
func extractLastAssistantMessage(data []byte) string {
	lines := bytes.Split(data, []byte("\n"))

	// Walk backwards to find last assistant message
	for i := len(lines) - 1; i >= 0; i-- {
		line := bytes.TrimSpace(lines[i])
		if len(line) == 0 {
			continue
		}

		var entry piSessionEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if entry.Type != "message" || len(entry.Message) == 0 {
			continue
		}

		var msg piMessage
		if err := json.Unmarshal(entry.Message, &msg); err != nil {
			continue
		}

		if msg.Role != "assistant" {
			continue
		}

		// Extract text from content blocks
		var blocks []piTextContent
		if err := json.Unmarshal(msg.Content, &blocks); err == nil {
			for _, block := range blocks {
				if block.Type == "text" && block.Text != "" {
					return block.Text
				}
			}
		}
	}

	return ""
}

// CalculateTokenUsage calculates token usage from pi JSONL transcript data.
// Only processes entries from startLine onwards (1-indexed).
func CalculateTokenUsage(data []byte, startLine int) *agent.TokenUsage {
	usage := &agent.TokenUsage{}
	lines := bytes.Split(data, []byte("\n"))
	lineNum := 0

	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		lineNum++
		if lineNum <= startLine {
			continue
		}

		var entry piSessionEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}

		if entry.Type != "message" || len(entry.Message) == 0 {
			continue
		}

		var msg piMessage
		if err := json.Unmarshal(entry.Message, &msg); err != nil {
			continue
		}

		if msg.Role != "assistant" || msg.Usage == nil {
			continue
		}

		usage.APICallCount++
		usage.InputTokens += msg.Usage.InputTokens
		usage.OutputTokens += msg.Usage.OutputTokens
		usage.CacheReadTokens += msg.Usage.CacheRead
		usage.CacheCreationTokens += msg.Usage.CacheWrite
	}

	return usage
}

// CalculateTokenUsageFromFile calculates token usage from a pi transcript file.
func CalculateTokenUsageFromFile(path string, startLine int) (*agent.TokenUsage, error) {
	if path == "" {
		return &agent.TokenUsage{}, nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // Reading from controlled transcript path
	if err != nil {
		if os.IsNotExist(err) {
			return &agent.TokenUsage{}, nil
		}
		return nil, fmt.Errorf("failed to read transcript: %w", err)
	}

	return CalculateTokenUsage(data, startLine), nil
}
