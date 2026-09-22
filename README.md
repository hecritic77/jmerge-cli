# jmerge-cli

`jmerge-cli` merges JSONL shards by a key field. For each key it keeps the record with the newest timestamp string, so later shards do not overwrite fresher data by accident.

## Quick start

```sh
go run . parts/*.jsonl --key id > merged.jsonl
```

Input records are JSON objects with a string key and a timestamp field (`updated_at`, `ts`, `timestamp`, or `time`). Records without a timestamp sort before records that have one.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--key` | required | Field used as the merge key. It must contain a non-empty string. |
| `--help`, `-h` | false | Print usage and exit. |

Flags can appear before or after the file list. Unknown flags stop the run with an error.

## Sample input

`parts/2024-06-01.jsonl`:

```json
{"id":"run-17","score":0.81,"ts":"2024-06-01T10:00:00Z"}
{"id":"run-18","score":0.72,"ts":"2024-06-01T10:05:00Z"}
```

`parts/2024-06-02.jsonl`:

```json
{"id":"run-17","score":0.94,"ts":"2024-06-02T09:30:00Z"}
```

## Sample output

```json
{"id":"run-17","score":0.94,"ts":"2024-06-02T09:30:00Z"}
{"id":"run-18","score":0.72,"ts":"2024-06-01T10:05:00Z"}
```

Output is one JSON object per line, sorted by key. Blank input lines are skipped.

## Development and tests

```sh
go test ./...
go vet ./...
```

The scanner accepts lines up to 1 MiB. A malformed line reports the file and line number, then exits with status 1.
