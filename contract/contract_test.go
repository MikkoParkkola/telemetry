package contract

import (
	"encoding/json"
	"testing"
)

func TestCorpusParsesAndIsMeaningful(t *testing.T) {
	rows := Cases()
	if len(rows) == 0 {
		t.Fatal("contract.json holds no cases")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row.Name == "" {
			t.Fatal("a corpus row has no name")
		}
		if seen[row.Name] {
			t.Fatalf("corpus repeats %q", row.Name)
		}
		seen[row.Name] = true
		if row.Status == 0 {
			t.Fatalf("%s: no status", row.Name)
		}
		if row.Status < 400 && row.Body == "" && row.Hex == "" {
			t.Fatalf("%s: accepted rows need a body or hex", row.Name)
		}
	}
	var rawAny []map[string]any
	if err := json.Unmarshal(Raw(), &rawAny); err != nil {
		t.Fatalf("raw corpus does not parse: %v", err)
	}
	if len(rawAny) != len(rows) {
		t.Fatalf("raw rows = %d, typed rows = %d", len(rawAny), len(rows))
	}
}
