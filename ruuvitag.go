package ruuvitag

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

// Prefix for manufacturer data handled by this package
var manufacturerID = []byte{0x99, 0x4}

// Error constants
var (
	ErrDataLength        = errors.New("unexpected Manufacturer data length")
	ErrInvalidValues     = errors.New("invalid values")
	ErrManufacturerID    = errors.New("unknown Manufacturer ID")
	ErrUnknownDataFormat = errors.New("unknown Ruuvi dataformat")
)

// Acceleration vector in mG
type Acceleration struct {
	X int16
	Y int16
	Z int16
}

func readBigEndianBinary(r io.Reader, data any) error {
	return binary.Read(r, binary.BigEndian, data)
}

func ParseRAWData(data []byte) (rd RuuviData, err error) {
	if !bytes.HasPrefix(data, manufacturerID) {
		err = ErrManufacturerID
		return
	} else if IsRAWv2(data) {
		rd, err = ParseRAWv2(data)
	} else if IsFormatv6(data) {
		rd, err = ParseFormatv6(data)
	}
	err = ErrUnknownDataFormat
	return
}
