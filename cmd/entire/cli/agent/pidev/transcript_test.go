package pidev

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCountLines(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"empty", "", 0},
		{"single line", `{"type":"header"}`, 1},
		{"two lines", "line1\nline2", 2},
		{"trailing newline", "line1\nline2\n", 2},
		{"blank lines", "line1\n\nline2\n\n", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := countLines([]byte(tt.input))
			if got != tt.want {
				t.Errorf("countLines() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGetTranscriptPosition(t *testing.T) {
	t.Parallel()

	t.Run("empty path", func(t *testing.T) {
		t.Parallel()
		ag := &PiAgent{}
		pos, err := ag.GetTranscriptPosition("")
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 0 {
			t.Errorf("position = %d, want 0", pos)
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		t.Parallel()
		ag := &PiAgent{}
		pos, err := ag.GetTranscriptPosition("/nonexistent/file.jsonl")
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 0 {
			t.Errorf("position = %d, want 0", pos)
		}
	})

	t.Run("file with content", func(t *testing.T) {
		t.Parallel()
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.jsonl")
		content := `{"type":"header","version":3}
{"type":"message","message":{"role":"user","content":"hello"}}
{"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"hi"}]}}
`
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		ag := &PiAgent{}
		pos, err := ag.GetTranscriptPosition(path)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 3 {
			t.Errorf("position = %d, want 3", pos)
		}
	})
}

func TestExtractModifiedFilesFromOffset(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.jsonl")
	content := `{"type":"header","version":3}
{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"file1.go"}}}
{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"file2.go"}}}
{"type":"message","message":{"role":"toolResult","toolName":"write","details":{"path":"file3.go"}}}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	ag := &PiAgent{}

	t.Run("from beginning", func(t *testing.T) {
		t.Parallel()
		files, pos, err := ag.ExtractModifiedFilesFromOffset(path, 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 4 {
			t.Errorf("position = %d, want 4", pos)
		}
		if len(files) != 3 {
			t.Errorf("files count = %d, want 3", len(files))
		}
	})

	t.Run("with offset", func(t *testing.T) {
		t.Parallel()
		files, pos, err := ag.ExtractModifiedFilesFromOffset(path, 2)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 4 {
			t.Errorf("position = %d, want 4", pos)
		}
		if len(files) != 2 {
			t.Errorf("files count = %d, want 2 (skipping first write)", len(files))
		}
	})

	t.Run("empty path", func(t *testing.T) {
		t.Parallel()
		files, pos, err := ag.ExtractModifiedFilesFromOffset("", 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 0 || len(files) != 0 {
			t.Errorf("expected empty results, got pos=%d files=%d", pos, len(files))
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		t.Parallel()
		files, pos, err := ag.ExtractModifiedFilesFromOffset("/nonexistent", 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if pos != 0 || len(files) != 0 {
			t.Errorf("expected empty results, got pos=%d files=%d", pos, len(files))
		}
	})
}

func TestCalculateTokenUsageFromFile(t *testing.T) {
	t.Parallel()

	t.Run("empty path", func(t *testing.T) {
		t.Parallel()
		usage, err := CalculateTokenUsageFromFile("", 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if usage.APICallCount != 0 {
			t.Errorf("APICallCount = %d, want 0", usage.APICallCount)
		}
	})

	t.Run("nonexistent file", func(t *testing.T) {
		t.Parallel()
		usage, err := CalculateTokenUsageFromFile("/nonexistent", 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if usage.APICallCount != 0 {
			t.Errorf("APICallCount = %d, want 0", usage.APICallCount)
		}
	})

	t.Run("file with usage data", func(t *testing.T) {
		t.Parallel()
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.jsonl")
		content := `{"type":"message","message":{"role":"assistant","content":[],"usage":{"inputTokens":50,"outputTokens":25,"cacheRead":5,"cacheWrite":2}}}
`
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		usage, err := CalculateTokenUsageFromFile(path, 0)
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		if usage.APICallCount != 1 {
			t.Errorf("APICallCount = %d, want 1", usage.APICallCount)
		}
		if usage.InputTokens != 50 {
			t.Errorf("InputTokens = %d, want 50", usage.InputTokens)
		}
	})
}
