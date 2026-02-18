package pidev

import "encoding/json"

// PiSettings represents the .pi/settings.json structure (project-local)
type PiSettings struct {
	Extensions []string `json:"extensions,omitempty"`
}

// sessionInfoRaw is the JSON structure from session-start/session-end/session-shutdown hooks
type sessionInfoRaw struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
}

// turnStartRaw is the JSON structure from turn-start hooks (before_agent_start / agent_start)
type turnStartRaw struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
	Prompt         string `json:"prompt,omitempty"`
}

// compactionRaw is the JSON structure from compaction hooks
type compactionRaw struct {
	SessionID      string `json:"session_id"`
	TranscriptPath string `json:"transcript_path"`
}

// Tool names used in pi that modify files
const (
	ToolWrite = "write"
	ToolEdit  = "edit"
)

// FileModificationTools lists tools that create or modify files in pi
var FileModificationTools = []string{
	ToolWrite,
	ToolEdit,
}

// piSessionEntry represents a single JSONL entry in a pi session file.
// Pi sessions use a tree structure with id/parentId linking.
type piSessionEntry struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Message json.RawMessage `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// piMessage represents a message in a pi session entry.
type piMessage struct {
	Role     string          `json:"role"`
	Content  json.RawMessage `json:"content,omitempty"`
	ToolName string          `json:"toolName,omitempty"`
	Details  json.RawMessage `json:"details,omitempty"`
	Usage    *piUsage        `json:"usage,omitempty"`
}

// piUsage represents token usage in a pi assistant message.
type piUsage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
	CacheRead    int `json:"cacheRead"`
	CacheWrite   int `json:"cacheWrite"`
}

// piToolCall represents a tool call content block.
type piToolCall struct {
	Type      string                 `json:"type"`
	ID        string                 `json:"id,omitempty"`
	Name      string                 `json:"name,omitempty"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// piTextContent represents a text content block.
type piTextContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}
