// Package contract is the shared wire contract between the Worker and every
// reference receiver: contract.json holds one request/response case per row,
// and both implementations replay the same file so they cannot drift apart.
package contract

import (
	_ "embed"
	"encoding/json"
)

//go:embed contract.json
var raw []byte

// Case is one corpus row. Hex replaces Body when set (raw bytes that are not
// clean UTF-8); ContentType defaults to application/json when empty; BodyCode
// pins the whole response body byte for byte; Record optionally carries the
// accepted payload as raw JSON for receivers that assert on it.
type Case struct {
	Name        string          `json:"name"`
	Body        string          `json:"body"`
	Hex         string          `json:"hex"`
	ContentType string          `json:"content_type"`
	Status      int             `json:"status"`
	BodyCode    string          `json:"body_code"`
	Record      json.RawMessage `json:"record"`
}

// Cases returns the corpus rows. The JSON is parsed once at package init; a
// corpus that does not parse panics, which is what a conformance fixture
// should do.
func Cases() []Case {
	var rows []Case
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic("contract.json does not parse: " + err.Error())
	}
	return rows
}

// Raw returns the corpus file verbatim, for tests that replay it directly.
func Raw() []byte { return raw }
