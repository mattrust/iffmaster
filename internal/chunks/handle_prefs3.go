// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// The structures in this file are not declared as __packed in the AROS headers.
// So the compiler has inserted padding bytes, which are part of the chunks.
// They are marked with "padding" in the comments.

// prefReader reads the fields of a structure one after another and collects
// them in result. After the first error all further reads are ignored, so that
// result contains the fields which could be read.
type prefReader struct {
	data   []byte
	offset uint32
	result StructResult
	err    error
}

// add appends a row to the result, unless there was an error.
func (r *prefReader) add(name string, value string) {
	if r.err == nil {
		r.result = append(r.result, StructRow{Name: name, Value: value})
	}
}

// skip ignores reserved and padding bytes.
func (r *prefReader) skip(count uint32) {
	r.offset += count
}

// ubyte reads an UBYTE without adding it to the result.
func (r *prefReader) ubyte() (value uint8) {
	if r.err == nil {
		value, r.err = getUbyte(r.data, &r.offset)
	}
	return value
}

// uword reads an UWORD without adding it to the result.
func (r *prefReader) uword() (value uint16) {
	if r.err == nil {
		value, r.err = getBeUword(r.data, &r.offset)
	}
	return value
}

// ulong reads an ULONG without adding it to the result.
func (r *prefReader) ulong() (value uint32) {
	if r.err == nil {
		value, r.err = getBeUlong(r.data, &r.offset)
	}
	return value
}

// text reads a string buffer without adding it to the result.
func (r *prefReader) text(bufLen uint32) (value string) {
	var buffer []byte
	if r.err == nil {
		buffer, r.err = getByteBuffer(r.data, &r.offset, bufLen)
	}
	return cStringToUtf8(buffer)
}

func (r *prefReader) addUbyte(name string) {
	value := r.ubyte()
	r.add(name, fmt.Sprintf("%d", value))
}

func (r *prefReader) addByte(name string) {
	value := int8(r.ubyte())
	r.add(name, fmt.Sprintf("%d", value))
}

func (r *prefReader) addUword(name string) {
	value := r.uword()
	r.add(name, fmt.Sprintf("%d", value))
}

func (r *prefReader) addWord(name string) {
	value := int16(r.uword())
	r.add(name, fmt.Sprintf("%d", value))
}

func (r *prefReader) addUlong(name string) {
	value := r.ulong()
	r.add(name, fmt.Sprintf("%d", value))
}

func (r *prefReader) addLong(name string) {
	value := int32(r.ulong())
	r.add(name, fmt.Sprintf("%d", value))
}

// addBool reads a BOOL, which has a size of 2 bytes.
func (r *prefReader) addBool(name string) {
	value := r.uword()
	r.add(name, yesNo(value != 0))
}

func (r *prefReader) addText(name string, bufLen uint32) {
	value := r.text(bufLen)
	r.add(name, value)
}

// addUbyteEnum reads an UBYTE which is an index of names.
func (r *prefReader) addUbyteEnum(name string, names []string) {
	value := r.ubyte()
	r.add(name, enumName(uint32(value), names))
}

// addUwordEnum reads an UWORD which is an index of names.
func (r *prefReader) addUwordEnum(name string, names []string) {
	value := r.uword()
	r.add(name, enumName(uint32(value), names))
}

// cStringToUtf8 converts an ISO-8859-1 string, which ends at the first NUL byte
// or at the end of the buffer, to UTF-8.
func cStringToUtf8(buffer []byte) string {
	text, _, _ := bytes.Cut(buffer, []byte{0})

	var result strings.Builder
	for _, char := range text {
		result.WriteRune(charmap.ISO8859_1.DecodeByte(char))
	}
	return result.String()
}

// enumName returns the name for value, or the number if it is out of range.
func enumName(value uint32, names []string) string {
	if value < uint32(len(names)) {
		return names[value]
	}
	return fmt.Sprintf("%d (unknown)", value)
}

// flagNames returns value as hexadecimal number followed by the names of the
// set bits. The first name belongs to bit 0.
func flagNames(value uint32, names []string) string {
	var set []string
	for bit, name := range names {
		if value&(1<<bit) != 0 {
			set = append(set, name)
		}
	}
	if len(set) == 0 {
		return fmt.Sprintf("0x%X", value)
	}
	return fmt.Sprintf("0x%X (%s)", value, strings.Join(set, ", "))
}

// yesNo returns the text for a boolean value.
func yesNo(value bool) string {
	if value {
		return "Yes"
	}
	return "No"
}

// handlePrefChrs processes the PREF.CHRS chunk.
func handlePrefChrs(data []byte) (StructResult, error) {
	log.Println("Handling PREF.CHRS chunk")

	// struct CharsetPrefs {
	//     ULONG cp_Reserved[4];
	//     ULONG cp_CodeSet;           /* IANA MIBenum, 0 if it has none */
	//     char  cp_Language[32];      /* empty for the default */
	//     char  cp_CodeSetName[32];
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // cp_Reserved
	r.addUlong("Code Set (MIBenum)")
	language := r.text(32)
	if language == "" {
		language = "(default)"
	}
	r.add("Language", language)
	r.addText("Code Set Name", 32)

	return r.result, r.err
}

// handlePrefPgfx processes the PREF.PGFX chunk.
func handlePrefPgfx(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PGFX chunk")

	// struct PrinterGfxPrefs
	// {
	//     LONG  pg_Reserved[4];
	//     UWORD pg_Aspect;
	//     UWORD pg_Shade;
	//     UWORD pg_Image;
	//     WORD  pg_Threshold;
	//     UBYTE pg_ColorCorrect;
	//     UBYTE pg_Dimensions;
	//     UBYTE pg_Dithering;
	//     /* 1 byte padding */
	//     UWORD pg_GraphicFlags;
	//     UBYTE pg_PrintDensity;
	//     /* 1 byte padding */
	//     UWORD pg_PrintMaxWidth;     /* in 1/10 of an inch */
	//     UWORD pg_PrintMaxHeight;    /* in 1/10 of an inch */
	//     UBYTE pg_PrintXOffset;      /* in 1/10 of an inch */
	//     UBYTE pg_PrintYOffset;      /* in 1/10 of an inch */
	//     /* 2 bytes padding if LONG is aligned to 4 bytes */
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // pg_Reserved
	r.addUwordEnum("Aspect", []string{"Horizontal", "Vertical"})
	r.addUwordEnum("Shade", []string{"Black & White", "Greyscale", "Color", "Greyscale 2"})
	r.addUwordEnum("Image", []string{"Positive", "Negative"})
	r.addWord("Threshold")
	colorCorrect := r.ubyte()
	r.add("Color Correct", flagNames(uint32(colorCorrect), []string{"Red", "Green", "Blue"}))
	r.addUbyteEnum("Dimensions", []string{"Ignore", "Bounded", "Absolute", "Pixel", "Multiply"})
	r.addUbyteEnum("Dithering", []string{"Ordered", "Halftone", "Floyd"})
	r.skip(1) // padding
	graphicFlags := r.uword()
	r.add("Graphic Flags", flagNames(uint32(graphicFlags),
		[]string{"Center Image", "Integer Scaling", "Anti Alias"}))
	r.addUbyte("Print Density")
	r.skip(1) // padding
	r.addUword("Max Width (1/10 inch)")
	r.addUword("Max Height (1/10 inch)")
	r.addUbyte("X Offset (1/10 inch)")
	r.addUbyte("Y Offset (1/10 inch)")

	return r.result, r.err
}

// handlePrefPspd processes the PREF.PSPD chunk.
func handlePrefPspd(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PSPD chunk")

	// All LONGs are aligned to 4 bytes, so there is no padding.
	//
	// struct PrinterPSPrefs
	// {
	//     LONG  ps_Reserved[4];
	//
	//     UBYTE ps_DriverMode;
	//     UBYTE ps_PaperFormat;
	//     UBYTE ps_Reserved1[2];
	//     LONG  ps_Copies;
	//     LONG  ps_PaperWidth;
	//     LONG  ps_PaperHeight;
	//     LONG  ps_HorizontalDPI;
	//     LONG  ps_VerticalDPI;
	//
	//     UBYTE ps_Font;
	//     UBYTE ps_Pitch;
	//     UBYTE ps_Orientation;
	//     UBYTE ps_Tab;
	//     UBYTE ps_Reserved2[8];
	//
	//     LONG  ps_LeftMargin;
	//     LONG  ps_RightMargin;
	//     LONG  ps_TopMargin;
	//     LONG  ps_BottomMargin;
	//     LONG  ps_FontPointSize;
	//     LONG  ps_Leading;
	//     UBYTE ps_Reserved3[8];
	//
	//     LONG  ps_LeftEdge;
	//     LONG  ps_TopEdge;
	//     LONG  ps_Width;
	//     LONG  ps_Height;
	//     UBYTE ps_Image;
	//     UBYTE ps_Shading;
	//     UBYTE ps_Dithering;
	//     UBYTE ps_Reserved4[9];
	//
	//     UBYTE ps_Aspect;
	//     UBYTE ps_ScalingType;
	//     UBYTE ps_Reserved5;
	//     UBYTE ps_Centering;
	//     UBYTE ps_Reserved6[8];
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // ps_Reserved
	r.addUbyteEnum("Driver Mode", []string{"PostScript", "Passthrough"})
	r.addUbyteEnum("Paper Format", []string{"US Letter", "US Legal", "A4", "Custom"})
	r.skip(2) // ps_Reserved1
	r.addLong("Copies")
	r.addLong("Paper Width")
	r.addLong("Paper Height")
	r.addLong("Horizontal DPI")
	r.addLong("Vertical DPI")

	r.addUbyteEnum("Font", []string{"Courier", "Times", "Helvetica", "Helvetica Narrow",
		"Avantgarde", "Bookman", "New Century", "Palatino", "Zapf Chancery"})
	r.addUbyteEnum("Pitch", []string{"Normal", "Compressed", "Expanded"})
	r.addUbyteEnum("Orientation", []string{"Portrait", "Landscape"})
	r.addUbyteEnum("Tab", []string{"4", "8", "Quarter", "Half", "Inch"})
	r.skip(8) // ps_Reserved2

	r.addLong("Left Margin")
	r.addLong("Right Margin")
	r.addLong("Top Margin")
	r.addLong("Bottom Margin")
	r.addLong("Font Point Size")
	r.addLong("Leading")
	r.skip(8) // ps_Reserved3

	r.addLong("Left Edge")
	r.addLong("Top Edge")
	r.addLong("Width")
	r.addLong("Height")
	r.addUbyteEnum("Image", []string{"Positive", "Negative"})
	r.addUbyteEnum("Shading", []string{"Black & White", "Greyscale", "Color"})
	r.addUbyteEnum("Dithering", []string{"Default", "Dotty", "Vertical", "Horizontal", "Diagonal"})
	r.skip(9) // ps_Reserved4

	r.addUbyteEnum("Aspect", []string{"Horizontal", "Vertical"})
	r.addUbyteEnum("Scaling Type", []string{"Aspect As Is", "Aspect Wide", "Aspect Tall",
		"Aspect Both", "Fits Wide", "Fits Tall", "Fits Both"})
	r.skip(1) // ps_Reserved5
	r.addUbyteEnum("Centering", []string{"None", "Horizontal", "Vertical", "Both"})

	return r.result, r.err
}

// handlePrefPtxt processes the PREF.PTXT chunk.
func handlePrefPtxt(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PTXT chunk")

	// struct PrinterTxtPrefs
	// {
	//     LONG  pt_Reserved[4];
	//     UBYTE pt_Driver[30];
	//     UBYTE pt_Port;
	//     /* 1 byte padding */
	//     UWORD pt_PaperType;
	//     UWORD pt_PaperSize;
	//     UWORD pt_PaperLength;       /* # of lines per page */
	//     UWORD pt_Pitch;
	//     UWORD pt_Spacing;
	//     UWORD pt_LeftMargin;
	//     UWORD pt_RightMargin;
	//     UWORD pt_Quality;
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // pt_Reserved
	r.addText("Driver", 30)
	r.addUbyteEnum("Port", []string{"Parallel", "Serial"})
	r.skip(1) // padding
	r.addUwordEnum("Paper Type", []string{"Fanfold", "Single"})
	r.addUwordEnum("Paper Size", []string{"US Letter", "US Legal", "Narrow Tractor", "Wide Tractor",
		"Custom", "A0", "A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8"})
	r.addUword("Paper Length (lines)")
	r.addUwordEnum("Pitch", []string{"Pica (10 cpi)", "Elite (12 cpi)", "Fine (17.1 cpi)"})
	r.addUwordEnum("Spacing", []string{"6 lpi", "8 lpi"})
	r.addUword("Left Margin")
	r.addUword("Right Margin")
	r.addUwordEnum("Quality", []string{"Draft", "Letter"})

	return r.result, r.err
}

// handlePrefPunt processes the PREF.PUNT chunk.
func handlePrefPunt(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PUNT chunk")

	// struct PrinterUnitPrefs
	// {
	//     LONG  pu_Reserved[4];
	//     LONG  pu_UnitNum;
	//     ULONG pu_OpenDeviceFlags;
	//     UBYTE pu_DeviceName[32];
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // pu_Reserved
	r.addLong("Unit Number")
	openDeviceFlags := r.ulong()
	r.add("Open Device Flags", fmt.Sprintf("0x%X", openDeviceFlags))
	r.addText("Device Name", 32)

	return r.result, r.err
}

// handlePrefPdev processes the PREF.PDEV chunk.
func handlePrefPdev(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PDEV chunk")

	// struct PrinterDeviceUnitPrefs
	// {
	//     LONG  pd_Reserved[4];
	//     LONG  pd_UnitNum;
	//     UBYTE pd_UnitName[32];
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // pd_Reserved
	r.addLong("Unit Number")
	r.addText("Unit Name", 32)

	return r.result, r.err
}

// handlePrefScrm processes the PREF.SCRM chunk.
func handlePrefScrm(data []byte) (StructResult, error) {
	log.Println("Handling PREF.SCRM chunk")

	// struct ScreenModePrefs
	// {
	//     ULONG smp_Reserved[4];
	//     ULONG smp_DisplayID;
	//     UWORD smp_Width;
	//     UWORD smp_Height;
	//     UWORD smp_Depth;
	//     UWORD smp_Control;
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // smp_Reserved
	displayID := r.ulong()
	r.add("Display ID", fmt.Sprintf("0x%08X", displayID))
	r.addUword("Width")
	r.addUword("Height")
	r.addUword("Depth")
	control := r.uword()
	r.add("Control", flagNames(uint32(control), []string{"Autoscroll"}))

	return r.result, r.err
}

// handlePrefSerl processes the PREF.SERL chunk.
func handlePrefSerl(data []byte) (StructResult, error) {
	log.Println("Handling PREF.SERL chunk")

	// struct SerialPrefs
	// {
	//     LONG  sp_Reserved[3];
	//     ULONG sp_Unit0Map;
	//     ULONG sp_BaudRate;
	//
	//     ULONG sp_InputBuffer;
	//     ULONG sp_OutputBuffer;
	//
	//     UBYTE sp_InputHandshake;
	//     UBYTE sp_OutputHandshake;
	//
	//     UBYTE sp_Parity;
	//     UBYTE sp_BitsPerChar;
	//     UBYTE sp_StopBits;
	//     /* 1 or 3 bytes padding */
	// };

	handshake := []string{"XON/XOFF", "RTS/CTS", "None"}

	r := prefReader{data: data}

	r.skip(3 * 4) // sp_Reserved
	r.addUlong("Unit 0 Map")
	r.addUlong("Baud Rate")
	r.addUlong("Input Buffer")
	r.addUlong("Output Buffer")
	r.addUbyteEnum("Input Handshake", handshake)
	r.addUbyteEnum("Output Handshake", handshake)
	r.addUbyteEnum("Parity", []string{"None", "Even", "Odd", "Mark", "Space"})
	r.addUbyte("Bits Per Char")
	r.addUbyte("Stop Bits")

	return r.result, r.err
}

// handlePrefSond processes the PREF.SOND chunk.
func handlePrefSond(data []byte) (StructResult, error) {
	log.Println("Handling PREF.SOND chunk")

	// struct SoundPrefs
	// {
	//     LONG  sop_Reserved[4];
	//     BOOL  sop_DisplayQueue;
	//     BOOL  sop_AudioQueue;
	//     UWORD sop_AudioType;
	//     UWORD sop_AudioVolume;
	//     UWORD sop_AudioPeriod;
	//     UWORD sop_AudioDuration;
	//     char  sop_AudioFileName[256];
	// };

	r := prefReader{data: data}

	r.skip(4 * 4) // sop_Reserved
	r.addBool("Display Queue")
	r.addBool("Audio Queue")
	r.addUwordEnum("Audio Type", []string{"Beep", "Sample"})
	r.addUword("Audio Volume")
	r.addUword("Audio Period")
	r.addUword("Audio Duration")
	r.addText("Audio File Name", 256)

	return r.result, r.err
}

// handlePrefPtrn processes the PREF.PTRN chunk.
func handlePrefPtrn(data []byte) (StructResult, error) {
	log.Println("Handling PREF.PTRN chunk")

	// struct WBPatternPrefs {
	//     ULONG   wbp_Reserved[4];
	//     UWORD   wbp_Which;
	//     UWORD   wbp_Flags;
	//     BYTE    wbp_Revision;
	//     BYTE    wbp_Depth;
	//     UWORD   wbp_DataLength;
	// };
	// It is followed by wbp_DataLength bytes with a pattern or a file name.

	const WBPF_PATTERN = 0x0001
	const WBPF_NOREMAP = 0x0010

	r := prefReader{data: data}

	r.skip(4 * 4) // wbp_Reserved
	r.addUwordEnum("Which", []string{"Root", "Drawer", "Screen"})

	flags := r.uword()
	r.add("Flags", fmt.Sprintf("0x%04X", flags))
	r.add("Pattern", yesNo(flags&WBPF_PATTERN != 0))
	r.add("No Remap", yesNo(flags&WBPF_NOREMAP != 0))
	r.add("Dither", enumName(uint32(flags>>8&3), []string{"Default", "Bad", "Good", "Best"}))
	r.add("Precision", enumName(uint32(flags>>10&3), []string{"Default", "Icon", "Image", "Exact"}))

	r.addByte("Revision")
	r.addByte("Depth")
	dataLength := r.uword()
	r.add("Data Length", fmt.Sprintf("%d", dataLength))

	if flags&WBPF_PATTERN == 0 {
		r.addText("File Name", uint32(dataLength))
	}

	return r.result, r.err
}

// handlePrefWbnc processes the PREF.WBNC chunk.
func handlePrefWbnc(data []byte) (StructResult, error) {
	log.Println("Handling PREF.WBNC chunk")

	// struct WorkbenchPrefs {
	//     ULONG               wbp_DefaultStackSize;
	//     ULONG               wbp_TypeRestartTime;
	//
	//     ULONG               wbp_IconPrecision;
	//     struct Rectangle    wbp_EmbossRect;
	//     BOOL                wbp_Borderless;
	//     /* 2 bytes padding if LONG is aligned to 4 bytes */
	//     LONG                wbp_MaxNameLength;
	//     BOOL                wbp_NewIconsSupport;
	//     BOOL                wbp_ColorIconSupport;
	// };

	// struct Rectangle
	// {
	//     WORD MinX;
	//     WORD MinY;
	//     WORD MaxX;
	//     WORD MaxY;
	// };

	// The size of the structure is 30 bytes on m68k, where LONG is aligned to
	// 2 bytes. On the other platforms it's 32 bytes because of the padding.
	const paddedSize = 32

	r := prefReader{data: data}

	r.addUlong("Default Stack Size")
	r.addUlong("Type Restart Time")
	r.addUlong("Icon Precision")
	minX, minY := int16(r.uword()), int16(r.uword())
	r.add("Emboss Rect Min x : y", fmt.Sprintf("%d : %d", minX, minY))
	maxX, maxY := int16(r.uword()), int16(r.uword())
	r.add("Emboss Rect Max x : y", fmt.Sprintf("%d : %d", maxX, maxY))
	r.addBool("Borderless")
	if len(data) == paddedSize {
		r.skip(2) // padding
	}
	r.addLong("Max Name Length")
	r.addBool("New Icons Support")
	r.addBool("Color Icon Support")

	return r.result, r.err
}

// handlePrefWbhd processes the PREF.WBHD chunk.
func handlePrefWbhd(data []byte) (StructResult, error) {
	log.Println("Handling PREF.WBHD chunk")

	// struct WorkbenchHiddenDevicePrefs {
	//     UBYTE   whdp_Name[0];
	// };

	r := prefReader{data: data}

	r.addText("Name", uint32(len(data)))

	return r.result, r.err
}

// wandererTags contains the names of the tags which are used by Wanderer.
var wandererTags = map[uint32]string{
	0x90000005: "Navigation Method",
	0x90000006: "Icon Drop Mode",
	0x90462020: "Display Flags",
	0x90462021: "Sort Flags",
	0x90462100: "Icon List Mode",
	0x90462101: "Label Text Mode",
	0x90462102: "Label Text Pen",
	0x90462103: "Label Text Shadow Pen",
	0x90462105: "Label Info Text Pen",
	0x90462106: "Label Info Text Shadow Pen",
	0x90462107: "Label Text Max Line Length",
	0x90462108: "Label Text Multi Line",
	0x90462109: "Label Text Multi Line On Focus",
	0x90462110: "Icon Horizontal Spacing",
	0x90462111: "Icon Vertical Spacing",
	0x90462112: "Icon Image Spacing",
	0x90462113: "Label Text Horizontal Padding",
	0x90462114: "Label Text Vertical Padding",
	0x90462115: "Label Text Border Width",
	0x90462116: "Label Text Border Height",
	0x90462117: "Drag Image Transparent",
	0x92000002: "Default Stack Size",
	0x9f100001: "Background Render Mode",
	0x9f100002: "Background Tile Mode",
	0x9f100003: "Background X Offset",
	0x9f100004: "Background Y Offset",
	0x9f300001: "Show Network Browser",
	0x9f400001: "Show User Files Folder",
	0x9f400002: "Use Desktop Folder",
}

// wandererTagOrder returns the byte order of a Wanderer tag list, or nil if data
// doesn't start with a tag. Wanderer uses little-endian, but there are old files
// with big-endian tags. The tags of Wanderer start with 0x9.
func wandererTagOrder(data []byte) binary.ByteOrder {
	if len(data) < 8 {
		return nil
	}
	if binary.LittleEndian.Uint32(data)>>28 == 0x9 {
		return binary.LittleEndian
	}
	if binary.BigEndian.Uint32(data)>>28 == 0x9 {
		return binary.BigEndian
	}
	return nil
}

// addWandererTags adds the tags of a list until TAG_DONE or the end of data.
func (r *prefReader) addWandererTags(data []byte, order binary.ByteOrder) {
	for ; len(data) >= 8; data = data[8:] {
		tag := order.Uint32(data)
		value := order.Uint32(data[4:])
		if tag == 0 { // TAG_DONE
			return
		}

		name, exists := wandererTags[tag]
		if !exists {
			name = fmt.Sprintf("Tag 0x%08X", tag)
		}

		text := fmt.Sprintf("%d", value)
		switch name {
		case "Navigation Method":
			text = enumName(value, []string{"Classic", "Enhanced"})
		case "Icon Drop Mode":
			text = enumName(value, []string{"Move", "Copy"})
		case "Icon List Mode":
			text = enumName(value, []string{"Grid", "Plain"})
		case "Label Text Mode":
			text = enumName(value, []string{"Outline", "Plain", "Drop Shadow"})
		case "Display Flags", "Sort Flags":
			text = fmt.Sprintf("0x%X", value)
		}
		r.add(name, text)
	}
}

// handlePrefWanr processes the PREF.WANR chunk.
func handlePrefWanr(data []byte) (StructResult, error) {
	log.Println("Handling PREF.WANR chunk")

	// The settings are stored as pairs of chunks. The first one is a header:
	//
	// struct WandererPrefsIFFChunkHeader
	// {
	//     char    wpIFFch_ChunkType[100];
	//     ULONG   wpIFFch_ChunkSize;    /* little-endian! */
	// };
	//
	// The content of the second one depends on wpIFFch_ChunkType:
	// - wanderer:global, wanderer:network: a list of tags
	// - wanderer:screentitle: a string
	// - wanderer:viewsettings.<name>: a string with the background, which is
	//   padded to a multiple of 4 bytes, followed by a list of tags
	//
	// struct TagItem32
	// {
	//     ULONG ti_Tag;
	//     ULONG ti_Data;
	// };

	const headerSize = 104

	r := prefReader{data: data}

	if len(data) == headerSize && bytes.HasPrefix(data, []byte("wanderer:")) {
		r.addText("Chunk Type", 100)
		r.add("Chunk Size", fmt.Sprintf("%d", binary.LittleEndian.Uint32(data[100:])))
		return r.result, r.err
	}

	if order := wandererTagOrder(data); order != nil {
		r.addWandererTags(data, order)
		return r.result, r.err
	}

	r.add("String", cStringToUtf8(data))
	if end := bytes.IndexByte(data, 0); end >= 0 {
		tags := (end + 1 + 3) / 4 * 4 // behind the NUL byte, rounded up
		if tags < len(data) {
			if order := wandererTagOrder(data[tags:]); order != nil {
				r.addWandererTags(data[tags:], order)
			}
		}
	}

	return r.result, r.err
}
