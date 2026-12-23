// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"fmt"
	"log"
)

// handleAnimAnhd processes the ANIM.ANHD chunk.
func handleAnimAnhd(data []byte) (StructResult, error) {
	log.Println("Handling ANIM.ANHD chunk")

	//typedef struct {
	//	UBYTE operation;
	//	UBYTE mask;
	//	UWORD w,h;
	//	WORD x,y;
	//	ULONG abstime;
	//	ULONG reltime;
	//	UBYTE interleave;
	//	UBYTE pad0;
	//	ULONG bits;
	//	ULONG pad[16];

	//	} AnimHeader;

	var offset uint32
	var result StructResult

	// handle operation
	operation, err := getUbyte(data, &offset)
	if err != nil {
		return result, nil
	}
	switch operation {
	case 0:
		result = append(result, StructRow{Name: "Operation", Value: "Direct"})
	case 1:
		result = append(result, StructRow{Name: "Operation", Value: "XOR"})
	case 2:
		result = append(result, StructRow{Name: "Operation", Value: "Long Delta"})
	case 3:
		result = append(result, StructRow{Name: "Operation", Value: "Short Delta"})
	case 4:
		result = append(result, StructRow{Name: "Operation", Value: "Short/Long Delta"})
	case 5:
		result = append(result, StructRow{Name: "Operation", Value: "Byte Vertical Delta"})
	case 6:
		result = append(result, StructRow{Name: "Operation", Value: "Stereo Op 5"})
	case 7:
		result = append(result, StructRow{Name: "Operation", Value: "Short/Long Vertical Delta"})
	case 74:
		result = append(result, StructRow{Name: "Operation", Value: "Graham"})
	}
	mask, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Mask", Value: fmt.Sprintf("%d", mask)})

	// handle w,h
	w, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	h, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Width : Height", Value: fmt.Sprintf("%d : %d", w, h)})

	// handle x,y
	x, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	y, err := getBeWord(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Position x : y", Value: fmt.Sprintf("%d : %d", x, y)})

	// handle abstime
	abstime, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Absolute Time", Value: fmt.Sprintf("%d", abstime)})

	// handle reltime
	reltime, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Relative Time", Value: fmt.Sprintf("%d", reltime)})

	// handle interleave
	interleave, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Interleave", Value: fmt.Sprintf("%d", interleave)})

	offset++ // ignore pad0

	// handle bits
	bits, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	/*
	   bit#    =0                   =1
	   0      short data          long data
	   1      store               XOR
	   2      separate info       one info for
	          for each plane      for all planes
	   3      not RLC             RLC (run length encoded)
	   4      horizontal          vertical
	   5      short info offsets  long info offsets
	*/
	if bits&(1<<0) == 0 { // bit 0 not set
		result = append(result, StructRow{Name: "Bit 0", Value: "Short Data"})
	} else {
		result = append(result, StructRow{Name: "Bit 0", Value: "Long Data"})
	}

	if bits&(1<<1) == 0 {
		result = append(result, StructRow{Name: "Bit 1", Value: "Store"})
	} else {
		result = append(result, StructRow{Name: "Bit 1", Value: "XOR"})
	}

	if bits&(1<<2) == 0 {
		result = append(result, StructRow{Name: "Bit 2", Value: "Separate Info"})
	} else {
		result = append(result, StructRow{Name: "Bit 2", Value: "One Info for All"})
	}

	if bits&(1<<3) == 0 {
		result = append(result, StructRow{Name: "Bit 3", Value: "Not RLC"})
	} else {
		result = append(result, StructRow{Name: "Bit 3", Value: "RLC"})
	}

	if bits&(1<<4) == 0 {
		result = append(result, StructRow{Name: "Bit 4", Value: "Horizontal"})
	} else {
		result = append(result, StructRow{Name: "Bit 4", Value: "Vertical"})
	}

	if bits&(1<<5) == 0 {
		result = append(result, StructRow{Name: "Bit 5", Value: "Short Info Offsets"})
	} else {
		result = append(result, StructRow{Name: "Bit 5", Value: "Long Info Offsets"})
	}

	return result, nil
}

// handleAnimDpan processes the ANIM.DPAN chunk.
func handleAnimDpan(data []byte) (StructResult, error) {
	log.Println("Handling ANIM.DPAN chunk")

	//typedef struct {
	//	UWORD version;
	//	UWORD nframes;
	//	ULONG flags;
	//} DPAnimChunk;

	var offset uint32
	var result StructResult

	//
	version, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Version", Value: fmt.Sprintf("%d", version)})

	// handle nframes
	nframes, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Number of Frames", Value: fmt.Sprintf("%d", nframes)})

	// handle flags
	flags, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Flags", Value: fmt.Sprintf("%032b", flags)})

	return result, nil
}
