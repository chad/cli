package pidev

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallHooks_FreshInstall(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}
	count, err := ag.InstallHooks(false, false)
	if err != nil {
		t.Fatalf("InstallHooks() error = %v", err)
	}

	// 5 hooks: session-start, session-end, turn-start, turn-end, compaction
	if count != 5 {
		t.Errorf("InstallHooks() count = %d, want 5", count)
	}

	// Verify extension file was created
	extensionPath := filepath.Join(tempDir, ".pi", "extensions", ExtensionFileName)
	data, err := os.ReadFile(extensionPath)
	if err != nil {
		t.Fatalf("failed to read extension file: %v", err)
	}

	content := string(data)

	// Should contain all hook names
	for _, hookName := range []string{"session-start", "session-end", "turn-start", "turn-end", "compaction"} {
		if !strings.Contains(content, hookName) {
			t.Errorf("extension should contain hook name %q", hookName)
		}
	}

	// Should reference "entire" command (used in the template literal as ${cmd})
	if !strings.Contains(content, "hooks pi") {
		t.Error("extension should contain 'hooks pi'")
	}

	// Should be TypeScript
	if !strings.Contains(content, "ExtensionAPI") {
		t.Error("extension should contain TypeScript ExtensionAPI import")
	}
}

func TestInstallHooks_LocalDev(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}
	count, err := ag.InstallHooks(true, false)
	if err != nil {
		t.Fatalf("InstallHooks() error = %v", err)
	}

	if count != 5 {
		t.Errorf("InstallHooks() count = %d, want 5", count)
	}

	extensionPath := filepath.Join(tempDir, ".pi", "extensions", ExtensionFileName)
	data, err := os.ReadFile(extensionPath)
	if err != nil {
		t.Fatalf("failed to read extension file: %v", err)
	}

	// Should use go run for local dev
	if !strings.Contains(string(data), "go run ./cmd/entire/main.go") {
		t.Error("localDev extension should use 'go run ./cmd/entire/main.go'")
	}
}

func TestInstallHooks_Idempotent(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}

	// First install
	count1, err := ag.InstallHooks(false, false)
	if err != nil {
		t.Fatalf("first InstallHooks() error = %v", err)
	}
	if count1 != 5 {
		t.Errorf("first InstallHooks() count = %d, want 5", count1)
	}

	// Second install (should detect already installed)
	count2, err := ag.InstallHooks(false, false)
	if err != nil {
		t.Fatalf("second InstallHooks() error = %v", err)
	}
	if count2 != 0 {
		t.Errorf("second InstallHooks() count = %d, want 0 (already installed)", count2)
	}
}

func TestInstallHooks_ForceReinstall(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}

	// First install
	_, err := ag.InstallHooks(false, false)
	if err != nil {
		t.Fatalf("first InstallHooks() error = %v", err)
	}

	// Force reinstall
	count, err := ag.InstallHooks(false, true)
	if err != nil {
		t.Fatalf("force InstallHooks() error = %v", err)
	}
	if count != 5 {
		t.Errorf("force InstallHooks() count = %d, want 5", count)
	}
}

func TestUninstallHooks(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}

	// Install first
	_, err := ag.InstallHooks(false, false)
	if err != nil {
		t.Fatalf("InstallHooks() error = %v", err)
	}

	// Verify installed
	if !ag.AreHooksInstalled() {
		t.Error("hooks should be installed after InstallHooks()")
	}

	// Uninstall
	if err := ag.UninstallHooks(); err != nil {
		t.Fatalf("UninstallHooks() error = %v", err)
	}

	// Verify uninstalled
	if ag.AreHooksInstalled() {
		t.Error("hooks should not be installed after UninstallHooks()")
	}
}

func TestUninstallHooks_NoFile(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}

	// Uninstall when nothing installed should not error
	if err := ag.UninstallHooks(); err != nil {
		t.Fatalf("UninstallHooks() error = %v", err)
	}
}

func TestAreHooksInstalled_NotInstalled(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	ag := &PiAgent{}
	if ag.AreHooksInstalled() {
		t.Error("AreHooksInstalled() = true, want false for fresh directory")
	}
}

func TestAreHooksInstalled_WrongContent(t *testing.T) {
	tempDir := t.TempDir()
	t.Chdir(tempDir)

	// Create an extension file that doesn't contain our hooks
	extensionDir := filepath.Join(tempDir, ".pi", "extensions")
	if err := os.MkdirAll(extensionDir, 0o750); err != nil {
		t.Fatalf("failed to create extension dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(extensionDir, ExtensionFileName), []byte("some other extension"), 0o600); err != nil {
		t.Fatalf("failed to write extension: %v", err)
	}

	ag := &PiAgent{}
	if ag.AreHooksInstalled() {
		t.Error("AreHooksInstalled() = true, want false for non-Entire extension")
	}
}

func TestGenerateExtension_Production(t *testing.T) {
	t.Parallel()

	content := generateExtension(false)

	if !strings.Contains(content, `"entire"`) {
		t.Error("production extension should use 'entire' command")
	}
	if strings.Contains(content, "go run") {
		t.Error("production extension should not use 'go run'")
	}
	if !strings.Contains(content, "session_start") {
		t.Error("extension should handle session_start event")
	}
	if !strings.Contains(content, "before_agent_start") {
		t.Error("extension should handle before_agent_start event")
	}
	if !strings.Contains(content, "agent_end") {
		t.Error("extension should handle agent_end event")
	}
	if !strings.Contains(content, "session_before_compact") {
		t.Error("extension should handle session_before_compact event")
	}
	if !strings.Contains(content, "session_shutdown") {
		t.Error("extension should handle session_shutdown event")
	}
}

func TestGenerateExtension_LocalDev(t *testing.T) {
	t.Parallel()

	content := generateExtension(true)

	if !strings.Contains(content, "go run ./cmd/entire/main.go") {
		t.Error("local dev extension should use 'go run ./cmd/entire/main.go'")
	}
}
