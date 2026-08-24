package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq006SourceContract(t *testing.T) {
    source, err := os.ReadFile("in_flight_pqueue.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "pq.down(i, n-1)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "pq.down(i, n+ 1)") {
        t.Fatalf("mutated source contract is still present")
    }
}
