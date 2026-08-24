package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq019SourceContract(t *testing.T) {
    source, err := os.ReadFile("client_v2.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "Deflate:             atomic.LoadInt32(&c.Deflate) == 1,") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "Deflate:             atomic.LoadInt32(&c.Deflate) != 1,") {
        t.Fatalf("mutated source contract is still present")
    }
}
