package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq001SourceContract(t *testing.T) {
    source, err := os.ReadFile("topic.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case t.channelUpdateChan <- 1:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case t.channelUpdateChan <=- 1:") {
        t.Fatalf("mutated source contract is still present")
    }
}
