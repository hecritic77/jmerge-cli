package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

const version = "0.1.0"

type options struct {
	key   string
	paths []string
	help  bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		printUsage(stdout)
		return nil
	}
	merged, err := MergeFiles(opts.paths, opts.key)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(merged))
	for key := range merged {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	out := bufio.NewWriter(stdout)
	for _, key := range keys {
		line, err := json.Marshal(merged[key])
		if err != nil {
			return fmt.Errorf("encode key %q: %w", key, err)
		}
		if _, err := out.Write(line); err != nil {
			return err
		}
		if err := out.WriteByte('\n'); err != nil {
			return err
		}
	}
	return out.Flush()
}

func parseArgs(args []string) (options, error) {
	var opts options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			opts.help = true
		case arg == "--key" || arg == "-key":
			if i+1 >= len(args) {
				return opts, errors.New("--key needs a value")
			}
			i++
			opts.key = args[i]
		case strings.HasPrefix(arg, "--key="):
			opts.key = strings.TrimPrefix(arg, "--key=")
		case strings.HasPrefix(arg, "-key="):
			opts.key = strings.TrimPrefix(arg, "-key=")
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			opts.paths = append(opts.paths, arg)
		}
	}
	if opts.help {
		return opts, nil
	}
	if opts.key == "" {
		return opts, errors.New("--key is required")
	}
	if len(opts.paths) == 0 {
		return opts, errors.New("pass at least one JSONL file")
	}
	return opts, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, "jmerge %s\n\n", version)
	fmt.Fprintln(w, "Usage: jmerge [flags] parts/*.jsonl")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --key string   field used as the merge key (required)")
	fmt.Fprintln(w, "  --help, -h     print this help")
}
