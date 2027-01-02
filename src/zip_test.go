package main

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Extraction tools refuse absolute paths and folders that look like files.
func TestZipHasPortableEntries(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "assets", "user", "repo")
	for _, dir := range []string{filepath.Join(repo, ".git"), filepath.Join(root, "src")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range map[string]string{"a.txt": "hello", ".git/HEAD": "ref"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(filepath.Join(root, "src"))

	zipRepositoriesFolder("user")

	archive, err := zip.OpenReader("../assets/user.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	var names []string
	for _, entry := range archive.File {
		names = append(names, entry.Name)
	}
	want := []string{"repo/", "repo/.git/", "repo/.git/HEAD", "repo/a.txt"}
	if !slices.Equal(names, want) {
		t.Fatalf("entries = %q, want %q", names, want)
	}
	file, err := archive.Open("repo/a.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if content, err := io.ReadAll(file); err != nil || string(content) != "hello" {
		t.Errorf("a.txt = %q, %v", content, err)
	}
}
