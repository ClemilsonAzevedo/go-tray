package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	releaseTagPattern = regexp.MustCompile(`^v\d{4}\.\d{2}\.\d{2}$`)
	tomlVersion       = regexp.MustCompile(`(?m)^Version = "[^"]+"(\r?)$`)
	goAppVersion      = regexp.MustCompile(`(?m)^(\s*appVersion\s*=\s*)"[^"]+"`)
)

type fileUpdate struct {
	path    string
	content []byte
	mode    os.FileMode
}

func main() {
	logger := log.New(os.Stderr, "", 0)
	if len(os.Args) != 2 {
		logger.Println("usage: release-version vYYYY.MM.DD")
		os.Exit(2)
	}
	if err := synchronizeAppVersion(".", os.Args[1]); err != nil {
		logger.Println(err)
		os.Exit(1)
	}
}

func synchronizeAppVersion(root, tag string) error {
	version, err := versionFromTag(tag)
	if err != nil {
		return err
	}

	files := []struct {
		path        string
		pattern     *regexp.Regexp
		replacement string
	}{
		{path: "FyneApp.toml", pattern: tomlVersion, replacement: `Version = "` + version + `"${1}`},
		{path: filepath.Join("cmd", "look-news", "FyneApp.toml"), pattern: tomlVersion, replacement: `Version = "` + version + `"${1}`},
		{path: filepath.Join("internal", "ui", "window_helpers.go"), pattern: goAppVersion, replacement: `${1}"` + version + `"`},
	}

	updates := make([]fileUpdate, 0, len(files))
	for _, file := range files {
		path := filepath.Join(root, file.path)
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", file.path, err)
		}

		matches := file.pattern.FindAllStringIndex(string(content), -1)
		if len(matches) != 1 {
			return fmt.Errorf("expected exactly one app version in %s, found %d", file.path, len(matches))
		}

		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", file.path, err)
		}
		updates = append(updates, fileUpdate{
			path:    path,
			content: file.pattern.ReplaceAll(content, []byte(file.replacement)),
			mode:    info.Mode().Perm(),
		})
	}

	for _, update := range updates {
		if err := os.WriteFile(update.path, update.content, update.mode); err != nil {
			return fmt.Errorf("write %s: %w", strings.TrimPrefix(update.path, root+string(filepath.Separator)), err)
		}
	}
	return nil
}

func versionFromTag(tag string) (string, error) {
	if !releaseTagPattern.MatchString(tag) {
		return "", fmt.Errorf("invalid release tag %q: expected vYYYY.MM.DD", tag)
	}

	date := strings.TrimPrefix(tag, "v")
	parsed, err := time.Parse("2006.01.02", date)
	if err != nil || parsed.Format("2006.01.02") != date {
		return "", fmt.Errorf("invalid release date in tag %q", tag)
	}

	return fmt.Sprintf("%d.%d.%d", parsed.Year(), int(parsed.Month()), parsed.Day()), nil
}
