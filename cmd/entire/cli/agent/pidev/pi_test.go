package pidev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/entireio/cli/cmd/entire/cli/agent"
)

// Test constants
const testSessionID = "abc123"

func TestNewPiAgent(t *testing.T) {
	t.Parallel()
	ag := NewPiAgent()
	if ag == nil {
		t.Fatal("NewPiAgent() returned nil")
	}

	pi, ok := ag.(*PiAgent)
	if !ok {
		t.Fatal("NewPiAgent() didn't return *PiAgent")
	}
	if pi == nil {
		t.Fatal("NewPiAgent() returned nil agent")
	}
}

func TestName(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	if name := ag.Name(); name != agent.AgentNamePi {
		t.Errorf("Name() = %q, want %q", name, agent.AgentNamePi)
	}
}

func TestType(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	if agType := ag.Type(); agType != agent.AgentTypePi {
		t.Errorf("Type() = %q, want %q", agType, agent.AgentTypePi)
	}
}

func TestDescription(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	desc := ag.Description()
	if desc == "" {
		t.Error("Description() returned empty string")
	}
	if !strings.Contains(desc, "pi") {
		t.Errorf("Description() = %q, should contain 'pi'", desc)
	}
}

func TestDetectPresence(t *testing.T) {
	t.Run("no .pi directory", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		ag := &PiAgent{}
		present, err := ag.DetectPresence()
		if err != nil {
			t.Fatalf("DetectPresence() error = %v", err)
		}
		if present {
			t.Error("DetectPresence() = true, want false")
		}
	})

	t.Run("with .pi directory", func(t *testing.T) {
		tempDir := t.TempDir()
		t.Chdir(tempDir)

		if err := os.Mkdir(".pi", 0o755); err != nil {
			t.Fatalf("failed to create .pi: %v", err)
		}

		ag := &PiAgent{}
		present, err := ag.DetectPresence()
		if err != nil {
			t.Fatalf("DetectPresence() error = %v", err)
		}
		if !present {
			t.Error("DetectPresence() = false, want true")
		}
	})
}

func TestGetHookConfigPath(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	path := ag.GetHookConfigPath()
	if path != ".pi/extensions/" {
		t.Errorf("GetHookConfigPath() = %q, want .pi/extensions/", path)
	}
}

func TestSupportsHooks(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	if !ag.SupportsHooks() {
		t.Error("SupportsHooks() = false, want true")
	}
}

func TestParseHookInput_SessionStart(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	input := `{"session_id": "` + testSessionID + `", "transcript_path": "/path/to/transcript.jsonl"}`

	hookInput, err := ag.ParseHookInput(agent.HookSessionStart, bytes.NewReader([]byte(input)))
	if err != nil {
		t.Fatalf("ParseHookInput() error = %v", err)
	}

	if hookInput.SessionID != testSessionID {
		t.Errorf("SessionID = %q, want %s", hookInput.SessionID, testSessionID)
	}
	if hookInput.SessionRef != "/path/to/transcript.jsonl" {
		t.Errorf("SessionRef = %q, want /path/to/transcript.jsonl", hookInput.SessionRef)
	}
}

func TestParseHookInput_UserPromptSubmit(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	input := `{"session_id": "` + testSessionID + `", "transcript_path": "/path/to/transcript.jsonl", "prompt": "write a test"}`

	hookInput, err := ag.ParseHookInput(agent.HookUserPromptSubmit, bytes.NewReader([]byte(input)))
	if err != nil {
		t.Fatalf("ParseHookInput() error = %v", err)
	}

	if hookInput.SessionID != testSessionID {
		t.Errorf("SessionID = %q, want %s", hookInput.SessionID, testSessionID)
	}
	if hookInput.UserPrompt != "write a test" {
		t.Errorf("UserPrompt = %q, want 'write a test'", hookInput.UserPrompt)
	}
}

func TestParseHookInput_Empty(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	_, err := ag.ParseHookInput(agent.HookSessionStart, bytes.NewReader([]byte("")))
	if err == nil {
		t.Error("ParseHookInput() should error on empty input")
	}
}

func TestParseHookInput_InvalidJSON(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	_, err := ag.ParseHookInput(agent.HookSessionStart, bytes.NewReader([]byte("not json")))
	if err == nil {
		t.Error("ParseHookInput() should error on invalid JSON")
	}
}

func TestGetSessionID(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	input := &agent.HookInput{SessionID: "test-session-123"}

	id := ag.GetSessionID(input)
	if id != "test-session-123" {
		t.Errorf("GetSessionID() = %q, want test-session-123", id)
	}
}

func TestProtectedDirs(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	dirs := ag.ProtectedDirs()
	if len(dirs) != 1 || dirs[0] != ".pi" {
		t.Errorf("ProtectedDirs() = %v, want [.pi]", dirs)
	}
}

func TestGetSessionDir(t *testing.T) {
	ag := &PiAgent{}

	t.Setenv("ENTIRE_TEST_PI_PROJECT_DIR", "/test/override")

	dir, err := ag.GetSessionDir("/some/repo")
	if err != nil {
		t.Fatalf("GetSessionDir() error = %v", err)
	}
	if dir != "/test/override" {
		t.Errorf("GetSessionDir() = %q, want /test/override", dir)
	}
}

func TestGetSessionDir_DefaultPath(t *testing.T) {
	ag := &PiAgent{}

	t.Setenv("ENTIRE_TEST_PI_PROJECT_DIR", "")

	dir, err := ag.GetSessionDir("/some/repo")
	if err != nil {
		t.Fatalf("GetSessionDir() error = %v", err)
	}

	if !filepath.IsAbs(dir) {
		t.Errorf("GetSessionDir() should return absolute path, got %q", dir)
	}
	if !strings.Contains(dir, ".pi") {
		t.Errorf("GetSessionDir() should contain .pi, got %q", dir)
	}
}

func TestFormatResumeCommand(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	cmd := ag.FormatResumeCommand("abc123")
	expected := "pi --resume abc123"
	if cmd != expected {
		t.Errorf("FormatResumeCommand() = %q, want %q", cmd, expected)
	}
}

func TestSanitizePathForPi(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"/Users/test/project", "---Users-test-project--"},
		{"simple", "--simple--"},
		{"/path/with spaces/dir", "---path-with-spaces-dir--"},
	}

	for _, tt := range tests {
		got := SanitizePathForPi(tt.input)
		if got != tt.want {
			t.Errorf("SanitizePathForPi(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestReadSession(t *testing.T) {
	tempDir := t.TempDir()

	transcriptPath := filepath.Join(tempDir, "transcript.jsonl")
	content := `{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"hello"}}
`
	if err := os.WriteFile(transcriptPath, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write transcript: %v", err)
	}

	ag := &PiAgent{}
	input := &agent.HookInput{
		SessionID:  "test-session",
		SessionRef: transcriptPath,
	}

	session, err := ag.ReadSession(input)
	if err != nil {
		t.Fatalf("ReadSession() error = %v", err)
	}

	if session.SessionID != "test-session" {
		t.Errorf("SessionID = %q, want test-session", session.SessionID)
	}
	if session.AgentName != agent.AgentNamePi {
		t.Errorf("AgentName = %q, want %q", session.AgentName, agent.AgentNamePi)
	}
	if len(session.NativeData) == 0 {
		t.Error("NativeData is empty")
	}
}

func TestReadSession_NoSessionRef(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	input := &agent.HookInput{SessionID: "test-session"}

	_, err := ag.ReadSession(input)
	if err == nil {
		t.Error("ReadSession() should error when SessionRef is empty")
	}
}

func TestWriteSession(t *testing.T) {
	tempDir := t.TempDir()
	transcriptPath := filepath.Join(tempDir, "transcript.jsonl")

	ag := &PiAgent{}
	session := &agent.AgentSession{
		SessionID:  "test-session",
		AgentName:  agent.AgentNamePi,
		SessionRef: transcriptPath,
		NativeData: []byte(`{"type":"header","version":3}`),
	}

	err := ag.WriteSession(session)
	if err != nil {
		t.Fatalf("WriteSession() error = %v", err)
	}

	data, err := os.ReadFile(transcriptPath)
	if err != nil {
		t.Fatalf("failed to read transcript: %v", err)
	}

	if string(data) != `{"type":"header","version":3}` {
		t.Errorf("transcript content = %q", string(data))
	}
}

func TestWriteSession_Nil(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	err := ag.WriteSession(nil)
	if err == nil {
		t.Error("WriteSession(nil) should error")
	}
}

func TestWriteSession_WrongAgent(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	session := &agent.AgentSession{
		AgentName:  "claude-code",
		SessionRef: "/path/to/file",
		NativeData: []byte("{}"),
	}

	err := ag.WriteSession(session)
	if err == nil {
		t.Error("WriteSession() should error for wrong agent")
	}
}

func TestWriteSession_NoSessionRef(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	session := &agent.AgentSession{
		AgentName:  agent.AgentNamePi,
		NativeData: []byte("{}"),
	}

	err := ag.WriteSession(session)
	if err == nil {
		t.Error("WriteSession() should error when SessionRef is empty")
	}
}

func TestWriteSession_NoNativeData(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	session := &agent.AgentSession{
		AgentName:  agent.AgentNamePi,
		SessionRef: "/path/to/file",
	}

	err := ag.WriteSession(session)
	if err == nil {
		t.Error("WriteSession() should error when NativeData is empty")
	}
}

func TestGetSupportedHooks(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}
	hooks := ag.GetSupportedHooks()

	expected := []agent.HookType{
		agent.HookSessionStart,
		agent.HookSessionEnd,
		agent.HookUserPromptSubmit,
		agent.HookStop,
	}

	if len(hooks) != len(expected) {
		t.Errorf("GetSupportedHooks() returned %d hooks, want %d", len(hooks), len(expected))
	}

	for i, hook := range expected {
		if i < len(hooks) && hooks[i] != hook {
			t.Errorf("GetSupportedHooks()[%d] = %v, want %v", i, hooks[i], hook)
		}
	}
}

func TestResolveSessionFile(t *testing.T) {
	t.Parallel()

	t.Run("finds existing pi-named file", func(t *testing.T) {
		t.Parallel()
		tmpDir := t.TempDir()
		ag := &PiAgent{}

		piFile := filepath.Join(tmpDir, "1234567890_abc123.jsonl")
		if err := os.WriteFile(piFile, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}

		result := ag.ResolveSessionFile(tmpDir, "abc123")
		if result != piFile {
			t.Errorf("ResolveSessionFile() = %q, want %q", result, piFile)
		}
	})

	t.Run("falls back to default when no match", func(t *testing.T) {
		t.Parallel()
		tmpDir := t.TempDir()
		ag := &PiAgent{}

		result := ag.ResolveSessionFile(tmpDir, "abc123")
		expected := filepath.Join(tmpDir, "abc123.jsonl")
		if result != expected {
			t.Errorf("ResolveSessionFile() = %q, want %q", result, expected)
		}
	})
}

// Chunking tests

func TestChunkTranscript_SmallContent(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	content := []byte(`{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"hello"}}`)

	chunks, err := ag.ChunkTranscript(content, agent.MaxChunkSize)
	if err != nil {
		t.Fatalf("ChunkTranscript() error = %v", err)
	}
	if len(chunks) != 1 {
		t.Errorf("Expected 1 chunk, got %d", len(chunks))
	}
}

func TestChunkTranscript_LargeContent(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	var lines []string
	for i := range 100 {
		msg := fmt.Sprintf(`{"type":"message","message":{"role":"user","content":"%s"}}`,
			strings.Repeat("x", 500)+fmt.Sprintf(" msg %d", i))
		lines = append(lines, msg)
	}
	content := []byte(strings.Join(lines, "\n"))

	maxSize := 5000
	chunks, err := ag.ChunkTranscript(content, maxSize)
	if err != nil {
		t.Fatalf("ChunkTranscript() error = %v", err)
	}

	if len(chunks) < 2 {
		t.Errorf("Expected at least 2 chunks for large content, got %d", len(chunks))
	}

	// Verify reassembly
	reassembled, err := ag.ReassembleTranscript(chunks)
	if err != nil {
		t.Fatalf("ReassembleTranscript() error = %v", err)
	}

	// Line counts should match
	originalLines := strings.Count(string(content), "\n") + 1
	reassembledLines := strings.Count(string(reassembled), "\n") + 1
	if originalLines != reassembledLines {
		t.Errorf("Reassembled line count = %d, want %d", reassembledLines, originalLines)
	}
}

func TestReassembleTranscript_SingleChunk(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	content := []byte(`{"type":"header","version":3}`)
	chunks := [][]byte{content}

	result, err := ag.ReassembleTranscript(chunks)
	if err != nil {
		t.Fatalf("ReassembleTranscript() error = %v", err)
	}

	if string(result) != string(content) {
		t.Errorf("ReassembleTranscript() = %q, want %q", result, content)
	}
}

func TestReassembleTranscript_MultipleChunks(t *testing.T) {
	t.Parallel()
	ag := &PiAgent{}

	chunk1 := []byte(`{"type":"header","version":3}`)
	chunk2 := []byte(`{"type":"message","message":{"role":"user","content":"hello"}}`)
	chunks := [][]byte{chunk1, chunk2}

	result, err := ag.ReassembleTranscript(chunks)
	if err != nil {
		t.Fatalf("ReassembleTranscript() error = %v", err)
	}

	expected := string(chunk1) + "\n" + string(chunk2)
	if string(result) != expected {
		t.Errorf("ReassembleTranscript() = %q, want %q", result, expected)
	}
}

// Token usage test

func TestCalculateTokenUsage(t *testing.T) {
	t.Parallel()

	data := []byte(`{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"hello"}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"hi"}],"usage":{"inputTokens":100,"outputTokens":50,"cacheRead":10,"cacheWrite":5}}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"more"}],"usage":{"inputTokens":200,"outputTokens":75,"cacheRead":20,"cacheWrite":0}}}
`)

	usage := CalculateTokenUsage(data, 0)

	if usage.APICallCount != 2 {
		t.Errorf("APICallCount = %d, want 2", usage.APICallCount)
	}
	if usage.InputTokens != 300 {
		t.Errorf("InputTokens = %d, want 300", usage.InputTokens)
	}
	if usage.OutputTokens != 125 {
		t.Errorf("OutputTokens = %d, want 125", usage.OutputTokens)
	}
	if usage.CacheReadTokens != 30 {
		t.Errorf("CacheReadTokens = %d, want 30", usage.CacheReadTokens)
	}
	if usage.CacheCreationTokens != 5 {
		t.Errorf("CacheCreationTokens = %d, want 5", usage.CacheCreationTokens)
	}
}

func TestCalculateTokenUsage_WithOffset(t *testing.T) {
	t.Parallel()

	data := []byte(`{"type":"header","version":3}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"first"}],"usage":{"inputTokens":100,"outputTokens":50,"cacheRead":0,"cacheWrite":0}}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"second"}],"usage":{"inputTokens":200,"outputTokens":75,"cacheRead":0,"cacheWrite":0}}}
`)

	// Skip first 2 lines (header + first assistant message)
	usage := CalculateTokenUsage(data, 2)

	if usage.APICallCount != 1 {
		t.Errorf("APICallCount = %d, want 1", usage.APICallCount)
	}
	if usage.InputTokens != 200 {
		t.Errorf("InputTokens = %d, want 200", usage.InputTokens)
	}
}

// Modified files extraction test

func TestExtractModifiedFiles(t *testing.T) {
	t.Parallel()

	// Simulate a pi session with write tool results
	data := []byte(`{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"write a file"}}
{"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","name":"write","arguments":{"path":"hello.go","content":"package main"}}]}}
{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"hello.go"}}}
{"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","name":"edit","arguments":{"path":"world.go"}}]}}
{"type":"message","message":{"role":"toolResult","toolName":"edit","details":{"path":"world.go"}}}
`)

	files := ExtractModifiedFiles(data)

	if len(files) != 2 {
		t.Fatalf("ExtractModifiedFiles() returned %d files, want 2: %v", len(files), files)
	}

	fileSet := make(map[string]bool)
	for _, f := range files {
		fileSet[f] = true
	}

	if !fileSet["hello.go"] {
		t.Error("Expected hello.go in modified files")
	}
	if !fileSet["world.go"] {
		t.Error("Expected world.go in modified files")
	}
}

func TestExtractModifiedFiles_NoDuplicates(t *testing.T) {
	t.Parallel()

	data := []byte(`{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"same.go"}}}
{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"same.go"}}}
`)

	files := ExtractModifiedFiles(data)
	if len(files) != 1 {
		t.Errorf("ExtractModifiedFiles() returned %d files, want 1 (no duplicates)", len(files))
	}
}

func TestExtractPrompts(t *testing.T) {
	t.Parallel()

	data := []byte(`{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"first prompt"}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"response"}]}}
{"type":"message","message":{"role":"user","content":"second prompt"}}
`)

	prompts, err := extractPromptsFromData(data, 0)
	if err != nil {
		t.Fatalf("extractPromptsFromData() error = %v", err)
	}

	if len(prompts) != 2 {
		t.Fatalf("Expected 2 prompts, got %d", len(prompts))
	}
	if prompts[0] != "first prompt" {
		t.Errorf("prompts[0] = %q, want 'first prompt'", prompts[0])
	}
	if prompts[1] != "second prompt" {
		t.Errorf("prompts[1] = %q, want 'second prompt'", prompts[1])
	}
}

func TestExtractLastAssistantMessage(t *testing.T) {
	t.Parallel()

	data := []byte(`{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"first"}]}}
{"type":"message","message":{"role":"user","content":"prompt"}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"last response"}]}}
`)

	result := extractLastAssistantMessage(data)
	if result != "last response" {
		t.Errorf("extractLastAssistantMessage() = %q, want 'last response'", result)
	}
}

// Integration: verify registration

func TestRegistration(t *testing.T) {
	t.Parallel()
	ag, err := agent.Get(agent.AgentNamePi)
	if err != nil {
		t.Fatalf("agent.Get(%q) error = %v", agent.AgentNamePi, err)
	}
	if ag.Name() != agent.AgentNamePi {
		t.Errorf("agent.Name() = %q, want %q", ag.Name(), agent.AgentNamePi)
	}
}

// Test user content extraction with array format

func TestExtractUserContent_String(t *testing.T) {
	t.Parallel()

	content := json.RawMessage(`"hello world"`)
	result := extractUserContent(content)
	if result != "hello world" {
		t.Errorf("extractUserContent() = %q, want 'hello world'", result)
	}
}

func TestExtractUserContent_Array(t *testing.T) {
	t.Parallel()

	content := json.RawMessage(`[{"type":"text","text":"hello"},{"type":"text","text":"world"}]`)
	result := extractUserContent(content)
	if result != "hello\nworld" {
		t.Errorf("extractUserContent() = %q, want 'hello\\nworld'", result)
	}
}

func TestExtractUserContent_Empty(t *testing.T) {
	t.Parallel()

	result := extractUserContent(nil)
	if result != "" {
		t.Errorf("extractUserContent(nil) = %q, want ''", result)
	}
}
