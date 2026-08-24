package nsqadmin

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNsq020SourceContract(t *testing.T) {
    source, err := os.ReadFile("nsqadmin.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(opts.NSQDHTTPAddresses) == 0 && len(opts.NSQLookupdHTTPAddresses) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(opts.NSQDHTTPAddresses) != 0 && len(opts.NSQLookupdHTTPAddresses) == 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
