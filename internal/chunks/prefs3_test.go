// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// be returns the values as big-endian bytes. Strings are added unchanged.
func be(values ...any) []byte {
	var buffer bytes.Buffer
	for _, value := range values {
		if text, ok := value.(string); ok {
			buffer.WriteString(text)
		} else if err := binary.Write(&buffer, binary.BigEndian, value); err != nil {
			panic(err)
		}
	}
	return buffer.Bytes()
}

// text returns a string buffer with the given size.
func text(value string, size int) []byte {
	return append([]byte(value), make([]byte, size-len(value))...)
}

// le returns the values as little-endian ULONGs.
func le(values ...uint32) []byte {
	var result []byte
	for _, value := range values {
		result = binary.LittleEndian.AppendUint32(result, value)
	}
	return result
}

// pad stands for a byte which must not appear in the result.
const pad = uint8(0xEE)

var reserved = bytes.Repeat([]byte{pad}, 16)

// The sizes are the result of sizeof() for x86_64, and for m68k where noted.
func TestPrefs3Handlers(t *testing.T) {
	workbench := []any{uint32(4096), uint32(3), uint32(7), int16(-4), int16(-3), int16(4), int16(3), int16(1)}
	workbenchRows := [][2]string{{"Default Stack Size", "4096"}, {"Type Restart Time", "3"},
		{"Icon Precision", "7"}, {"Emboss Rect Min x : y", "-4 : -3"}, {"Emboss Rect Max x : y", "4 : 3"},
		{"Borderless", "Yes"}, {"Max Name Length", "25"}, {"New Icons Support", "No"},
		{"Color Icon Support", "Yes"}}

	gfx := be(reserved, uint16(1), uint16(2), uint16(0), int16(-7), uint8(5), uint8(1), uint8(2), pad,
		uint16(5), uint8(2), pad, uint16(80), uint16(110), uint8(3), uint8(4))
	gfxRows := [][2]string{{"Aspect", "Vertical"}, {"Shade", "Color"}, {"Image", "Positive"},
		{"Threshold", "-7"}, {"Color Correct", "0x5 (Red, Blue)"}, {"Dimensions", "Bounded"},
		{"Dithering", "Floyd"}, {"Graphic Flags", "0x5 (Center Image, Anti Alias)"},
		{"Print Density", "2"}, {"Max Width (1/10 inch)", "80"}, {"Max Height (1/10 inch)", "110"},
		{"X Offset (1/10 inch)", "3"}, {"Y Offset (1/10 inch)", "4"}}

	var tests = []struct {
		name string
		id   string
		data []byte
		size int
		want [][2]string
	}{
		{"CHRS", "CHRS", be(reserved, uint32(5), text("czech", 32), text("ISO-8859-2", 32)), 84,
			[][2]string{{"Code Set (MIBenum)", "5"}, {"Language", "czech"}, {"Code Set Name", "ISO-8859-2"}}},
		{"CHRS default", "CHRS", be(reserved, uint32(4), text("", 32), text("ISO-8859-1", 32)), 84,
			[][2]string{{"Code Set (MIBenum)", "4"}, {"Language", "(default)"}, {"Code Set Name", "ISO-8859-1"}}},
		{"PGFX", "PGFX", append(bytes.Clone(gfx), pad, pad), 40, gfxRows},
		{"PGFX m68k", "PGFX", gfx, 38, gfxRows},
		{"PSPD", "PSPD", be(reserved, uint8(1), uint8(2), pad, pad,
			int32(1), int32(2), int32(3), int32(4), int32(5),
			uint8(8), uint8(1), uint8(1), uint8(4), reserved[:8],
			int32(6), int32(7), int32(8), int32(9), int32(10), int32(11), reserved[:8],
			int32(-12), int32(13), int32(14), int32(15), uint8(1), uint8(2), uint8(4), reserved[:9],
			uint8(1), uint8(6), pad, uint8(3), reserved[:8]), 124,
			[][2]string{{"Driver Mode", "Passthrough"}, {"Paper Format", "A4"}, {"Copies", "1"},
				{"Paper Width", "2"}, {"Paper Height", "3"}, {"Horizontal DPI", "4"}, {"Vertical DPI", "5"},
				{"Font", "Zapf Chancery"}, {"Pitch", "Compressed"}, {"Orientation", "Landscape"}, {"Tab", "Inch"},
				{"Left Margin", "6"}, {"Right Margin", "7"}, {"Top Margin", "8"}, {"Bottom Margin", "9"},
				{"Font Point Size", "10"}, {"Leading", "11"}, {"Left Edge", "-12"}, {"Top Edge", "13"},
				{"Width", "14"}, {"Height", "15"}, {"Image", "Negative"}, {"Shading", "Color"},
				{"Dithering", "Diagonal"}, {"Aspect", "Vertical"}, {"Scaling Type", "Fits Both"},
				{"Centering", "Both"}}},
		{"PTXT", "PTXT", be(reserved, text("PostScript", 30), uint8(1), pad, uint16(1), uint16(9), uint16(65),
			uint16(1), uint16(0), uint16(5), uint16(75), uint16(1)), 64,
			[][2]string{{"Driver", "PostScript"}, {"Port", "Serial"}, {"Paper Type", "Single"},
				{"Paper Size", "A4"}, {"Paper Length (lines)", "65"}, {"Pitch", "Elite (12 cpi)"},
				{"Spacing", "6 lpi"}, {"Left Margin", "5"}, {"Right Margin", "75"}, {"Quality", "Letter"}}},
		{"PUNT", "PUNT", be(reserved, int32(2), uint32(0x10), text("printtofile", 32)), 56,
			[][2]string{{"Unit Number", "2"}, {"Open Device Flags", "0x10"}, {"Device Name", "printtofile"}}},
		{"PDEV", "PDEV", be(reserved, int32(2), text("Unit 2", 32)), 52,
			[][2]string{{"Unit Number", "2"}, {"Unit Name", "Unit 2"}}},
		{"SCRM", "SCRM", be(reserved, uint32(0x101C00), uint16(800), uint16(600), uint16(24), uint16(1)), 28,
			[][2]string{{"Display ID", "0x00101C00"}, {"Width", "800"}, {"Height", "600"}, {"Depth", "24"},
				{"Control", "0x1 (Autoscroll)"}}},
		{"SERL", "SERL", be(reserved[:12], uint32(0), uint32(9600), uint32(512), uint32(1024),
			uint8(0), uint8(2), uint8(1), uint8(8), uint8(1), pad, pad, pad), 36,
			[][2]string{{"Unit 0 Map", "0"}, {"Baud Rate", "9600"}, {"Input Buffer", "512"},
				{"Output Buffer", "1024"}, {"Input Handshake", "XON/XOFF"}, {"Output Handshake", "None"},
				{"Parity", "Even"}, {"Bits Per Char", "8"}, {"Stop Bits", "1"}}},
		{"SOND", "SOND", be(reserved, int16(1), int16(0), uint16(1), uint16(64), uint16(428), uint16(10),
			text("SYS:b\xfcp", 256)), 284,
			[][2]string{{"Display Queue", "Yes"}, {"Audio Queue", "No"}, {"Audio Type", "Sample"},
				{"Audio Volume", "64"}, {"Audio Period", "428"}, {"Audio Duration", "10"},
				{"Audio File Name", "SYS:büp"}}},
		{"PTRN", "PTRN", be(reserved, uint16(1), uint16(0x0B10), int8(-1), int8(2), uint16(7), "SYS:pic"), 31,
			[][2]string{{"Which", "Drawer"}, {"Flags", "0x0B10"}, {"Pattern", "No"}, {"No Remap", "Yes"},
				{"Dither", "Best"}, {"Precision", "Image"}, {"Revision", "-1"}, {"Depth", "2"},
				{"Data Length", "7"}, {"File Name", "SYS:pic"}}},
		{"WBNC", "WBNC", append(be(workbench...), be(pad, pad, int32(25), int16(0), int16(1))...), 32,
			workbenchRows},
		{"WBNC m68k", "WBNC", append(be(workbench...), be(int32(25), int16(0), int16(1))...), 30,
			workbenchRows},
		{"WBHD", "WBHD", []byte("DF0:\x00"), 5, [][2]string{{"Name", "DF0:"}}},
		{"WANR header", "WANR", append(text("wanderer:global", 100), le(24)...), 104,
			[][2]string{{"Chunk Type", "wanderer:global"}, {"Chunk Size", "24"}}},
		{"WANR global", "WANR", le(0x90000005, 1, 0x90000006, 0, 0x9f400099, 7, 0, 0, 0x90000005, 0), 40,
			[][2]string{{"Navigation Method", "Enhanced"}, {"Icon Drop Mode", "Move"}, {"Tag 0x9F400099", "7"}}},
		{"WANR title", "WANR", []byte("Wanderer %wv\x00"), 13, [][2]string{{"String", "Wanderer %wv"}}},
		{"WANR empty title", "WANR", []byte{0}, 1, [][2]string{{"String", ""}}},
		{"WANR view little-endian", "WANR", append([]byte("5:x.jpg\x00"), le(0x90462100, 1, 0x90462020, 0x82)...), 24,
			[][2]string{{"String", "5:x.jpg"}, {"Icon List Mode", "Plain"}, {"Display Flags", "0x82"}}},
		{"WANR view big-endian", "WANR", be("2:p0\x00", pad, pad, pad, uint32(0x90462101), uint32(2)), 16,
			[][2]string{{"String", "2:p0"}, {"Label Text Mode", "Drop Shadow"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.data) != tt.size {
				t.Fatalf("Size of test data: got %d, want %d", len(tt.data), tt.size)
			}

			_, result, err := GetStructData("PREF."+tt.id, tt.data)
			if err != nil {
				t.Fatal(err)
			}
			if len(result) != len(tt.want) {
				t.Errorf("Rows: got %d, want %d", len(result), len(tt.want))
			}
			for i := 0; i < min(len(result), len(tt.want)); i++ {
				if got := [2]string{result[i].Name, result[i].Value}; got != tt.want[i] {
					t.Errorf("Row %d: got %q, want %q", i, got, tt.want[i])
				}
			}

			// truncated data must never lead to a panic
			for size := range tt.data {
				_, _, _ = GetStructData("PREF."+tt.id, tt.data[:size])
			}
		})
	}
}

func TestPrefs3Truncated(t *testing.T) {
	result, err := handlePrefScrm(be(reserved, uint32(1), uint16(800)))
	if err == nil {
		t.Error("Error: got nil")
	}
	if len(result) != 2 || result[1].Value != "800" {
		t.Errorf("Got %v, want the rows before the error", result)
	}
}

func TestChunkTypeOfChrs(t *testing.T) {
	for _, tt := range [][2]string{{"PREF", "PREF.CHRS"}, {"FTXT", "(any).CHRS"}} {
		data := be("FORM", uint32(14), tt[0], "CHRS", uint32(2), "ab")
		chunk, err := ReadIFFFile(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		if got := chunk.Childs[0].ChType; got != tt[1] {
			t.Errorf("Got %s, want %s", got, tt[1])
		}
	}
}
