package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSynchronizeAppVersionFromTag(t *testing.T) {
	root := t.TempDir()
	writeVersionFiles(t, root, `Version = "2026.12.8"`, `Version = "2026.12.8"`, `appVersion = "2026.12.8"`)

	if err := synchronizeAppVersion(root, "v2026.12.13"); err != nil {
		t.Fatalf("synchronizeAppVersion() error = %v", err)
	}

	for _, path := range []string{"FyneApp.toml", "cmd/look-news/FyneApp.toml"} {
		content := readFile(t, filepath.Join(root, path))
		if !strings.Contains(content, `Version = "2026.12.13"`) {
			t.Errorf("%s does not contain the release version: %s", path, content)
		}
	}

	content := readFile(t, filepath.Join(root, "internal/ui/window_helpers.go"))
	if !strings.Contains(content, `appVersion = "2026.12.13"`) {
		t.Errorf("window_helpers.go does not contain the release version: %s", content)
	}
}

func TestSynchronizeAppVersionWithWindowsLineEndings(t *testing.T) {
	root := t.TempDir()
	rootTOML := "Name = \"Look News\"\r\nVersion = \"2026.12.8\"\r\nBuild = 1\r\n"
	commandTOML := rootTOML
	goSource := "const (\r\n\tappVersion = \"2026.12.8\"\r\n)\r\n"
	writeVersionFiles(t, root, rootTOML, commandTOML, goSource)

	if err := synchronizeAppVersion(root, "v2026.12.13"); err != nil {
		t.Fatalf("synchronizeAppVersion() error = %v", err)
	}

	for _, path := range []string{"FyneApp.toml", "cmd/look-news/FyneApp.toml"} {
		content := readFile(t, filepath.Join(root, path))
		if !strings.Contains(content, "Version = \"2026.12.13\"\r\n") {
			t.Errorf("%s did not retain Windows line endings while updating the version: %q", path, content)
		}
	}
}

func TestSynchronizeAppVersionRejectsInvalidTag(t *testing.T) {
	root := t.TempDir()
	writeVersionFiles(t, root, `Version = "2026.12.8"`, `Version = "2026.12.8"`, `appVersion = "2026.12.8"`)

	if err := synchronizeAppVersion(root, "v2026.02.30"); err == nil {
		t.Fatal("synchronizeAppVersion() accepted an invalid calendar date")
	}

	content := readFile(t, filepath.Join(root, "FyneApp.toml"))
	if !strings.Contains(content, `Version = "2026.12.8"`) {
		t.Fatalf("invalid tag changed metadata: %s", content)
	}
}

func TestVersionFromTagUsesUnpaddedDate(t *testing.T) {
	version, err := versionFromTag("v2026.01.09")
	if err != nil {
		t.Fatalf("versionFromTag() error = %v", err)
	}
	if version != "2026.1.9" {
		t.Fatalf("versionFromTag() = %q, want %q", version, "2026.1.9")
	}
}

func TestSynchronizeAppVersionValidatesAllFilesBeforeWriting(t *testing.T) {
	root := t.TempDir()
	writeVersionFiles(t, root, `Version = "2026.12.8"`, "Name = \"Look News\"", `appVersion = "2026.12.8"`)

	if err := synchronizeAppVersion(root, "v2026.12.13"); err == nil {
		t.Fatal("synchronizeAppVersion() succeeded without a version field in every metadata file")
	}

	content := readFile(t, filepath.Join(root, "FyneApp.toml"))
	if !strings.Contains(content, `Version = "2026.12.8"`) {
		t.Fatalf("metadata was partially changed after validation failed: %s", content)
	}
}

func writeVersionFiles(t *testing.T, root, rootTOML, commandTOML, appVersion string) {
	t.Helper()

	files := map[string]string{
		"FyneApp.toml":                  rootTOML,
		"cmd/look-news/FyneApp.toml":    commandTOML,
		"internal/ui/window_helpers.go": appVersion,
	}
	for path, content := range files {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("create directory for %s: %v", path, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}
