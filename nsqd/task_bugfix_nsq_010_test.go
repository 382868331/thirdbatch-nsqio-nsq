package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq010SourceContract(t *testing.T) {
    source, err := os.ReadFile("in_flight_pqueue.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "i := (j - 1) / 2 // parent") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "i := (j - 1) * 2 // parent") {
        t.Fatalf("mutated source contract is still present")
    }
}
