// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"image/color"
	"testing"
)

func TestCmapColors(t *testing.T) {
	_, result, err := GetStructData("ILBM.CMAP", []byte{255, 0, 0, 1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	want := StructResult{
		{"Color 0", "255 : 0 : 0", color.NRGBA{255, 0, 0, 255}},
		{"Color 1", "1 : 2 : 3", color.NRGBA{1, 2, 3, 255}},
	}
	if len(result) != len(want) {
		t.Fatalf("Rows: got %d, want %d", len(result), len(want))
	}
	for i := range want {
		if result[i] != want[i] {
			t.Errorf("Row %d: got %v, want %v", i, result[i], want[i])
		}
	}
}

func TestPaletteColors(t *testing.T) {
	// reserved longs, 2 * 32 pens, 32 color specs
	data := make([]byte, 16+128+32*8)
	copy(data[16+128:], []byte{0, 5, 0xff, 0xff, 0x80, 0, 0, 0})

	_, result, err := GetStructData("PREF.PALT", data)
	if err != nil {
		t.Fatal(err)
	}
	if result[0].Color != nil {
		t.Errorf("Pen: got color %v, want nil", result[0].Color)
	}
	want := StructRow{"Color 0", "5: 65535, 32768, 0", color.NRGBA64{0xffff, 0x8000, 0, 0xffff}}
	if result[64] != want {
		t.Errorf("Color: got %v, want %v", result[64], want)
	}
}
