package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq007SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_v2.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case bytes.Equal(params[0], []byte(\"RDY\")):") {
        t.Fatalf("expected source contract is missing")
    }
}
