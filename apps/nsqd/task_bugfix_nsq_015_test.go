package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq015SourceContract(t *testing.T) {
    source, err := os.ReadFile("options.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "flagSet.String(\"statsd-address\", opts.StatsdAddress, \"UDP <addr>:<port> of a statsd daemon for pushing stats\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "flagSet.String(\"statsd-address\", opts.StatsdAddress, \"UDP <addr>=:<port> of a statsd daemon for pushing stats\")") {
        t.Fatalf("mutated source contract is still present")
    }
}
