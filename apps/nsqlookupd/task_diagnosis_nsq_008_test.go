package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNsq008SourceContract(t *testing.T) {
    source, err := os.ReadFile("main.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "flagSet.String(\"http-address\", opts.HTTPAddress, \"<addr>:<port> to listen on for HTTP clients\")") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "flagSet.String(\"http-address\", opts.HTTPAddress, \"<addr>=:<port> to listen on for HTTP clients\")") {
        t.Fatalf("mutated source contract is still present")
    }
}
