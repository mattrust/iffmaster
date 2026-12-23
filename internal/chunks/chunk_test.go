// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"bytes"
	"testing"
)

func TestReadIFFFile(t *testing.T) {
	var tests = []struct {
		name       string
		input      string
		wantChilds int
		wantIsErr  bool
	}{
		{"Valid", "FORM\x00\x00\x00\x0eILBMNAME\x00\x00\x00\x02ab", 1, false},
		{"Group without childs", "FORM\x00\x00\x00\x04ILBM", 0, false},
		{"Empty chunk at end of file", "FORM\x00\x00\x00\x0cILBMNAME\x00\x00\x00\x00", 1, false},
		// the FORM size promises more data than the file contains
		{"Truncated at chunk boundary", "FORM\x00\x00\x00\x20ILBMNAME\x00\x00\x00\x02ab", 0, true},
		{"Truncated after SubID", "FORM\x00\x00\x00\x20ILBM", 0, true},
		{"Empty file", "", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunk, err := ReadIFFFile(bytes.NewReader([]byte(tt.input)), int64(len(tt.input)))
			if (err != nil) != tt.wantIsErr {
				t.Fatalf("Error: got %v, want error %t", err, tt.wantIsErr)
			}
			if err == nil && len(chunk.Childs) != tt.wantChilds {
				t.Errorf("Childs: got %d, want %d", len(chunk.Childs), tt.wantChilds)
			}
		})
	}
}
