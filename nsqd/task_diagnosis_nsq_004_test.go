package nsqd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisNsq004SourceContract(t *testing.T) {
    source, err := os.ReadFile("protocol_v2.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if count < 0 || count > p.nsqd.getOpts().MaxRdyCount {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if count < 0 || count >= p.nsqd.getOpts().MaxRdyCount {") {
        t.Fatalf("mutated source contract is still present")
    }
}
