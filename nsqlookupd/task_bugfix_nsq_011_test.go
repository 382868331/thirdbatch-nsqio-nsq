package nsqlookupd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq011SourceContract(t *testing.T) {
    source, err := os.ReadFile("registration_db.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer r.Unlock()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "r.Unlock()") {
        t.Fatalf("mutated source contract is still present")
    }
}
