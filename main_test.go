package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMergeFilesKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	first := writeTestFile(t, dir, "a.jsonl", `{"id":"run-1","score":1,"ts":"2024-01-01T00:00:00Z"}
{"id":"run-2","score":2,"ts":"2024-01-02T00:00:00Z"}
`)
	second := writeTestFile(t, dir, "b.jsonl", `{"id":"run-1","score":9,"ts":"2024-01-03T00:00:00Z"}
`)
	merged, err := MergeFiles([]string{second, first}, "id")
	if err != nil {
		t.Fatal(err)
	}
	if got := merged["run-1"]["score"]; got != float64(9) {
		t.Fatalf("run-1 score = %v", got)
	}
	if len(merged) != 2 {
		t.Fatalf("merged length = %d", len(merged))
	}
}

func TestMergeFilesMissingKey(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "bad.jsonl", `{"score":1}`+"\n")
	_, err := MergeFiles([]string{path}, "id")
	if err == nil || !strings.Contains(err.Error(), "missing key field") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseArgsInterspersed(t *testing.T) {
	opts, err := parseArgs([]string{"parts/a.jsonl", "--key", "id", "parts/b.jsonl"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.key != "id" || len(opts.paths) != 2 {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestRunSortsKeys(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "runs.jsonl", `{"id":"b","ts":"2024-01-02T00:00:00Z"}
{"id":"a","ts":"2024-01-01T00:00:00Z"}
`)
	var out bytes.Buffer
	if err := run([]string{path, "--key", "id"}, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"id":"a"`) {
		t.Fatalf("output = %q", out.String())
	}
}
