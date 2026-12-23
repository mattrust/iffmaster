// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"fmt"
	"image/color"
	"log"
)

// handleIlbmBmhd processes the ILBM.BMHD chunk.
func handleIlbmBmhd(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.BMHD chunk")

	//typedef struct {
	//  UWORD       w, h;
	//	WORD        x, y;
	//	UBYTE       nPlanes;
	//	Masking     masking;
	//	Compression compression;
	//	UBYTE       pad1;
	//	UWORD       transparentColor;
	//	UBYTE       xAspect, yAspect;
	//	WORD        pageWidth, pageHeight;
	//  } BitmapHeader;

	var offset uint32
	var result StructResult

	// handle w, h
	w, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	h, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Width : Height", Value: fmt.Sprintf("%d : %d", w, h)})

	// handle x, y
	x, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	y, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Position x : y", Value: fmt.Sprintf("%d : %d", x, y)})

	// handle nPlanes
	nPlanes, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Number of planes", Value: fmt.Sprintf("%d", nPlanes)})

	// handle masking
	masking, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	switch masking {
	case 0:
		result = append(result, StructRow{Name: "Masking", Value: "None"})
	case 1:
		result = append(result, StructRow{Name: "Masking", Value: "Has Mask"})
	case 2:
		result = append(result, StructRow{Name: "Masking", Value: "Has Transparent Color"})
	case 3:
		result = append(result, StructRow{Name: "Masking", Value: "Lasso"})
	}

	// handle compression
	compression, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	switch compression {
	case 0:
		result = append(result, StructRow{Name: "Compression", Value: "None"})
	case 1:
		result = append(result, StructRow{Name: "Compression", Value: "Byte Run 1"})
	}

	offset++ // ignore pad1

	// handle transparentColor
	transparentColor, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Transparent Color", Value: fmt.Sprintf("%d", transparentColor)})

	// handle xAspect, yAspect
	xAspect, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	yAspect, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Aspect Ratio x : y", Value: fmt.Sprintf("%d : %d", xAspect, yAspect)})

	// handle pageWidth, pageHeight
	pageWidth, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	pageHeight, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Page Width : Height", Value: fmt.Sprintf("%d : %d", pageWidth, pageHeight)})

	return result, nil
}

// handleIlbmCmap processes the ILBM.CMAP chunk.
func handleIlbmCmap(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.CMAP chunk")

	//typedef struct {
	//	UBYTE red, green, blue;
	//	} ColorRegister;
	//typedef ColorRegister ColorMap[n];

	var offset uint32
	var result StructResult

	n := len(data) / 3

	for i := 0; i < n; i++ {
		red := data[offset]
		green := data[offset+1]
		blue := data[offset+2]
		result = append(result, StructRow{
			Name:  fmt.Sprintf("Color %d", i),
			Value: fmt.Sprintf("%d : %d : %d", red, green, blue),
			Color: color.NRGBA{R: red, G: green, B: blue, A: 0xff}})
		offset += 3
	}
	return result, nil
}

// handleIlbmGrab processes the ILBM.GRAB chunk.
func handleIlbmGrab(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.GRAB chunk")

	//typedef struct {
	//	WORD x, y;
	//} Point2D;

	var offset uint32
	var result StructResult

	x, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	y, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Position x : y", Value: fmt.Sprintf("%d : %d", x, y)})

	return result, nil
}

// handleIlbmCamg processes the ILBM.CAMG chunk.
func handleIlbmCamg(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.CAMG chunk")

	var offset uint32
	var result StructResult

	viewMode, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}

	// TODO: decode viewMode
	result = append(result, StructRow{Name: "View Mode", Value: fmt.Sprintf("%032b", viewMode)})

	return result, nil
}

// handleIlbmDpi processes the ILBM.DPI chunk.
func handleIlbmDpi(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.DPI chunk")

	// typedef struct {
	//	UWORD dpi_x;
	//	UWORD dpi_y;
	// } DPIHeader ;

	var offset uint32
	var result StructResult

	hDPI, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Horizontal DPI", Value: fmt.Sprintf("%d", hDPI)})

	vDPI, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Vertical DPI", Value: fmt.Sprintf("%d", vDPI)})

	return result, err
}

// handleIlbmDest processes the ILBM.DEST chunk.
func handleIlbmDest(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.DEST chunk")

	//typedef struct {
	//	UBYTE depth;
	//	UBYTE pad1;
	//	UWORD planePick;
	//	UWORD planeOnOff;
	//	UWORD planeMask;
	//} Destmerge;

	var offset uint32
	var result StructResult

	depth, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Depth", Value: fmt.Sprintf("%d", depth)})

	offset++ // ignore pad1

	// handle planePick
	planePick, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Plane Pick", Value: fmt.Sprintf("%032b", planePick)})

	// handle planeOnOff
	planeOnOff, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Plane On/Off", Value: fmt.Sprintf("%032b", planeOnOff)})

	// handle planeMask
	planeMask, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Plane Mask", Value: fmt.Sprintf("%032b", planeMask)})

	return result, nil
}

// handleIlbmSplt processes the ILBM.SPLT chunk.
func handleIlbmSprt(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.SPRT chunk")

	// typedef UWORD SpritePrecedence;

	var offset uint32
	var result StructResult

	spritePrecedence, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Sprite Precedence", Value: fmt.Sprintf("%d", spritePrecedence)})

	return result, nil
}

// handleIlbmCrng processes the ILBM.CRNG chunk.
func handleIlbmCrng(data []byte) (StructResult, error) {
	log.Println("Handling ILBM.CRNG chunk")

	//typedef struct {
	//	WORD  pad1;
	//	WORD  rate;
	//	WORD  flags;
	//	UBYTE low, high;
	//} CRange;

	var offset uint32
	var result StructResult

	offset += 2 // ignore pad1

	// handle rate
	rate, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Rate", Value: fmt.Sprintf("%d", rate)})

	// handle flags
	flags, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	if flags&1 == 1 {
		result = append(result, StructRow{Name: "Flags", Value: "Active"})
	}
	if flags&2 == 2 {
		result = append(result, StructRow{Name: "Flags", Value: "Reverse"})
	}

	// handle low
	low, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Low", Value: fmt.Sprintf("%d", low)})

	// handle high
	high, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "High", Value: fmt.Sprintf("%d", high)})

	return result, nil
}
