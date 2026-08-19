package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

func MergeFiles(paths []string, keyField string) (map[string]map[string]any, error) {
	merged := make(map[string]map[string]any)
	stamps := make(map[string]string)
	ordered := append([]string(nil), paths...)
	sort.Strings(ordered)
	for _, path := range ordered {
		if err := mergeFile(path, keyField, merged, stamps); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

func mergeFile(path, keyField string, merged map[string]map[string]any, stamps map[string]string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var raw map[string]any
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return fmt.Errorf("%s:%d: parse JSON: %w", path, lineNo, err)
		}
		if raw == nil {
			return fmt.Errorf("%s:%d: expected a JSON object", path, lineNo)
		}
		key, err := stringField(raw, keyField)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		stamp := recordStamp(raw)
		if oldStamp, ok := stamps[key]; ok && stamp < oldStamp {
			continue
		}
		merged[key] = raw
		stamps[key] = stamp
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%s: read: %w", path, err)
	}
	return nil
}

func stringField(raw map[string]any, name string) (string, error) {
	v, ok := raw[name]
	if !ok {
		return "", fmt.Errorf("missing key field %q", name)
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("key field %q must be a non-empty string", name)
	}
	return s, nil
}

func recordStamp(raw map[string]any) string {
	for _, name := range []string{"updated_at", "ts", "timestamp", "time"} {
		if s, ok := raw[name].(string); ok && s != "" {
			return s
		}
	}
	return ""
}
