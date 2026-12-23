// Copyright (c) 2025 - 2027 Matthias Rustler
// Licensed under the MIT License - see LICENSE for details

package chunks

import (
	"fmt"
	"log"
)

// handle8svxVhdr processes the 8SVX.VHDR chunk.
func handle8svxVhdr(data []byte) (StructResult, error) {
	log.Println("Handling 8SVX.VHDR chunk")

	//typedef struct {
	//	ULONG oneShotHiSamples,
	//		  repeatHiSamples,
	//		  samplesPerHiCycle;
	//	UWORD samplesPerSec;
	//	UBYTE ctOctave,
	//		  sCompression;
	//	Fixed volume;
	//	} Voice8Header;

	var offset uint32
	var result StructResult

	// handle oneShotHiSamples
	oneShotHiSamples, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "One Shot Hi Samples", Value: fmt.Sprintf("%d", oneShotHiSamples)})

	// handle repeatHiSamples
	repeatHiSamples, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Repeat Hi Samples", Value: fmt.Sprintf("%d", repeatHiSamples)})

	// handle samplesPerHiCycle
	samplesPerHiCycle, err := getBeUlong(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Samples Per Hi Cycle", Value: fmt.Sprintf("%d", samplesPerHiCycle)})

	// handle samplesPerSec
	samplesPerSec, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Samples Per Sec", Value: fmt.Sprintf("%d", samplesPerSec)})

	// handle ctOctave
	ctOctave, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Octave", Value: fmt.Sprintf("%d", ctOctave)})

	// handle sCompression
	sCompression, err := getUbyte(data, &offset)
	if err != nil {
		return result, err
	}
	switch sCompression {
	case 0:
		result = append(result, StructRow{Name: "Compression", Value: "None"})
	case 1:
		result = append(result, StructRow{Name: "Compression", Value: "Fibonacci-Delta-Encoded"})
	}

	// handle volume
	volume, err := getBeLong(data, &offset) // TODO: handle Fixed type (16 bit left, 16 bit right)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Volume", Value: fmt.Sprintf("%d", volume)})

	return result, nil
}

// handle8svxAtakRlse processes the 8SVX.ATAK or 8SVX.RLSE chunk.
func handle8svxAtakRlse(data []byte) (StructResult, error) {
	log.Println("Handling 8SVX.ATAK or 8SVX.RLSE chunk")

	//typedef struct {
	//	UWORD duration;
	//	Fixed dest;
	//	} EGPoint;

	var offset uint32
	var result StructResult

	// handle duration
	duration, err := getBeUword(data, &offset)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Duration", Value: fmt.Sprintf("%d", duration)})

	// handle dest
	dest, err := getBeLong(data, &offset) // TODO: handle Fixed type (16 bit left, 16 bit right)
	if err != nil {
		return result, err
	}
	result = append(result, StructRow{Name: "Dest", Value: fmt.Sprintf("%d", dest)})

	return result, nil
}
