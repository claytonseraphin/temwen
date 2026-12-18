// Package jsonl decodes single lines of JSONL data files strictly.
package jsonl

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Decode decodes one JSON object from line into v. A key with no matching
// struct field is an error (a misplaced key must not be silently ignored), and
// so is anything after the object, which json.Unmarshal also rejects.
func Decode(line []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	// Decode stops after one value; make sure nothing follows it.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("unexpected data after the JSON object")
	}
	return nil
}
