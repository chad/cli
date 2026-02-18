// Package pidev implements the Agent interface for pi (pi.dev).
package pidev

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/entireio/cli/cmd/entire/cli/agent"
	"github.com/entireio/cli/cmd/entire/cli/paths"
)

//nolint:gochecknoinits // Agent self-registration is the intended pattern
func init() {
	agent.Register(agent.AgentNamePi, NewPiAgent)
}

// PiAgent implements the Agent interface for pi (pi.dev).
//
//nolint:revive // PiAgent is clearer than Agent in this context
type PiAgent struct{}

// NewPiAgent creates a new pi agent instance.
func NewPiAgent() agent.Agent {
	return &PiAgent{}
}

// Name returns the agent registry key.
func (p *PiAgent) Name() agent.AgentName {
	return agent.AgentNamePi
}

// Type returns the agent type identifier.
func (p *PiAgent) Type() agent.AgentType {
	return agent.AgentTypePi
}

// Description returns a human-readable description.
func (p *PiAgent) Description() string {
	return "pi - pi.dev coding agent"
}

// DetectPresence checks if pi is configured in the repository.
func (p *PiAgent) DetectPresence() (bool, error) {
	repoRoot, err := paths.RepoRoot()
	if err != nil {
		repoRoot = "."
	}

	// Check for .pi directory (project-local config)
	piDir := filepath.Join(repoRoot, ".pi")
	if _, err := os.Stat(piDir); err == nil {
		return true, nil
	}
	return false, nil
}

// GetHookConfigPath returns the path to pi's extension config.
// Pi uses extensions rather than a settings.json hook config,
// so this returns the extension directory path.
func (p *PiAgent) GetHookConfigPath() string {
	return ".pi/extensions/"
}

// SupportsHooks returns true as pi supports lifecycle hooks via extensions.
func (p *PiAgent) SupportsHooks() bool {
	return true
}

// ParseHookInput parses pi hook input from stdin.
func (p *PiAgent) ParseHookInput(hookType agent.HookType, reader io.Reader) (*agent.HookInput, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read input: %w", err)
	}

	if len(data) == 0 {
		return nil, errors.New("empty input")
	}

	input := &agent.HookInput{
		HookType:  hookType,
		Timestamp: time.Now(),
		RawData:   make(map[string]interface{}),
	}

	switch hookType {
	case agent.HookUserPromptSubmit:
		var raw turnStartRaw
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("failed to parse turn start input: %w", err)
		}
		input.SessionID = raw.SessionID
		input.SessionRef = raw.TranscriptPath
		input.UserPrompt = raw.Prompt

	case agent.HookSessionStart, agent.HookSessionEnd, agent.HookStop:
		var raw sessionInfoRaw
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("failed to parse session info: %w", err)
		}
		input.SessionID = raw.SessionID
		input.SessionRef = raw.TranscriptPath
	}

	return input, nil
}

// GetSessionID extracts the session ID from hook input.
func (p *PiAgent) GetSessionID(input *agent.HookInput) string {
	return input.SessionID
}

// ProtectedDirs returns directories that pi uses for config/state.
func (p *PiAgent) ProtectedDirs() []string { return []string{".pi"} }

// ResolveSessionFile returns the path to a pi session file.
// Pi names session files as <timestamp>_<uuid>.jsonl.
func (p *PiAgent) ResolveSessionFile(sessionDir, agentSessionID string) string {
	// Try to find existing file matching pi's naming convention
	pattern := filepath.Join(sessionDir, "*_"+agentSessionID+".jsonl")
	matches, err := filepath.Glob(pattern)
	if err == nil && len(matches) > 0 {
		return matches[len(matches)-1]
	}

	// Fallback: construct a default path
	return filepath.Join(sessionDir, agentSessionID+".jsonl")
}

// GetSessionDir returns the directory where pi stores session transcripts.
// Pi stores sessions in ~/.pi/agent/sessions/--<path>--/
func (p *PiAgent) GetSessionDir(repoPath string) (string, error) {
	// Check for test environment override
	if override := os.Getenv("ENTIRE_TEST_PI_PROJECT_DIR"); override != "" {
		return override, nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	projectDir := SanitizePathForPi(repoPath)
	return filepath.Join(homeDir, ".pi", "agent", "sessions", projectDir), nil
}

// ReadSession reads a session from pi's storage (JSONL session file).
func (p *PiAgent) ReadSession(input *agent.HookInput) (*agent.AgentSession, error) {
	if input.SessionRef == "" {
		return nil, errors.New("session reference (transcript path) is required")
	}

	data, err := os.ReadFile(input.SessionRef)
	if err != nil {
		return nil, fmt.Errorf("failed to read transcript: %w", err)
	}

	modifiedFiles := ExtractModifiedFiles(data)

	return &agent.AgentSession{
		SessionID:     input.SessionID,
		AgentName:     p.Name(),
		SessionRef:    input.SessionRef,
		StartTime:     time.Now(),
		NativeData:    data,
		ModifiedFiles: modifiedFiles,
	}, nil
}

// WriteSession writes a session to pi's storage (JSONL session file).
func (p *PiAgent) WriteSession(session *agent.AgentSession) error {
	if session == nil {
		return errors.New("session is nil")
	}

	if session.AgentName != "" && session.AgentName != p.Name() {
		return fmt.Errorf("session belongs to agent %q, not %q", session.AgentName, p.Name())
	}

	if session.SessionRef == "" {
		return errors.New("session reference (transcript path) is required")
	}

	if len(session.NativeData) == 0 {
		return errors.New("session has no native data to write")
	}

	if err := os.WriteFile(session.SessionRef, session.NativeData, 0o600); err != nil {
		return fmt.Errorf("failed to write transcript: %w", err)
	}

	return nil
}

// FormatResumeCommand returns the command to resume a pi session.
func (p *PiAgent) FormatResumeCommand(sessionID string) string {
	return "pi --resume " + sessionID
}

// SanitizePathForPi converts a repo path to pi's session directory format.
// Pi replaces / with - and wraps with --.
var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]`)

func SanitizePathForPi(path string) string {
	return "--" + nonAlphanumericRegex.ReplaceAllString(path, "-") + "--"
}

// TranscriptAnalyzer interface implementation

// GetTranscriptPosition returns the current line count of a pi transcript.
// Pi uses JSONL format, so position is the number of lines.
func (p *PiAgent) GetTranscriptPosition(path string) (int, error) {
	if path == "" {
		return 0, nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // Path comes from agent hook input
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to read transcript: %w", err)
	}

	return countLines(data), nil
}

// ExtractModifiedFilesFromOffset extracts files modified since a given line number.
// For pi (JSONL format), offset is the starting line number.
func (p *PiAgent) ExtractModifiedFilesFromOffset(path string, startOffset int) (files []string, currentPosition int, err error) {
	if path == "" {
		return nil, 0, nil
	}

	data, readErr := os.ReadFile(path) //nolint:gosec // Path comes from agent hook input
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("failed to read transcript: %w", readErr)
	}

	return extractModifiedFilesFromData(data, startOffset)
}

// ChunkTranscript splits a pi JSONL transcript at line boundaries.
func (p *PiAgent) ChunkTranscript(content []byte, maxSize int) ([][]byte, error) {
	chunks, err := agent.ChunkJSONL(content, maxSize)
	if err != nil {
		return nil, fmt.Errorf("failed to chunk JSONL transcript: %w", err)
	}
	return chunks, nil
}

// ReassembleTranscript concatenates JSONL chunks.
func (p *PiAgent) ReassembleTranscript(chunks [][]byte) ([]byte, error) {
	return agent.ReassembleJSONL(chunks), nil
}
