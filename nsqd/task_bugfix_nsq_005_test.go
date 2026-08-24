package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq005SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_v2.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err := client.Auth(string(body)); err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if err := client.Auth(string(body)); err == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
