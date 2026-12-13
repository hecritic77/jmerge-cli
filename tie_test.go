package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMergeFilesTieUsesLaterPath(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.jsonl")
	b := filepath.Join(dir, "b.jsonl")
	if err := os.WriteFile(a, []byte(`{"id":"run-1","score":1,"ts":"2024-01-01T00:00:00Z"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(`{"id":"run-1","score":2,"ts":"2024-01-01T00:00:00Z"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	merged, err := MergeFiles([]string{b, a}, "id")
	if err != nil {
		t.Fatal(err)
	}
	if got := merged["run-1"]["score"]; got != float64(2) {
		t.Fatalf("score = %v", got)
	}
}
