package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixNsq002SourceContract(t *testing.T) {
    source, err := os.ReadFile("nsqd.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if prefixWithHost[len(prefixWithHost)-1] != '.' {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if prefixWithHost[len(prefixWithHost)-1] == '.' {") {
        t.Fatalf("mutated source contract is still present")
    }
}
