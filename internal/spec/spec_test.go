package spec

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestEmbedded(t *testing.T) {
	if _, err := Embedded(); err != nil {
		t.Fatal(err)
	}
}

// A key that the generator writes and this package doesn't know would be ignored silently.
func TestEmbeddedHasOnlyKnownKeys(t *testing.T) {
	decoder := json.NewDecoder(bytes.NewReader(embedded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&Spec{}); err != nil {
		t.Fatal(err)
	}
}

func TestParseRefuses(t *testing.T) {
	cases := map[string]struct{ spec, message string }{
		"another version": {`{"specVersion": 2}`, "only knows version 1"},
		"no version":      {`{}`, "only knows version 1"},
		"an unknown codec": {
			`{"specVersion": 1, "resources": {"a": {"attributes": {"b": {"type": "string", "codec": "new"}}}}}`,
			"a.b has the codec",
		},
		"an unknown type": {
			`{"specVersion": 1, "resources": {"a": {"attributes": {"b": {"type": "date"}}}}}`,
			"a.b has the type",
		},
		"a secret in an untyped list": {
			`{"specVersion": 1, "resources": {"a": {"attributes": {"b": {"type": "list", "element": {"type": "object", "attributes": {
				"c": {"type": "dynamic"}, "d": {"type": "string", "writeOnly": {"version": "./e"}}}}}}}}}`,
			"a.b.d is write-only",
		},
	}

	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(test.spec))
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("got %v", err)
			}
		})
	}
}
