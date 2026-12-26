package ruuvitag

import "bytes"

var manufacturerFormatV6 = []byte{0x99, 0x04, 0x06}

// IsRAWv2 tests wether the byte slice data begins with the prefix 0x99 0x4 0x5
func IsFormatv6(data []byte) bool {
	return bytes.HasPrefix(data, manufacturerFormatV6)
}

func ParseFormatv6(data []byte) (RuuviData, error) {
	if len(data) < 22 { // 0x99 0x04 + data
		return RuuviData{}, ErrDataLength
	}

	if !bytes.HasPrefix(data, manufacturerID) {
		return RuuviData{}, ErrManufacturerID
	}

	var d dataFormat6

	r := bytes.NewReader(data[2:22])

	if err := readBigEndianBinary(r, &d); err != nil {
		return RuuviData{}, err
	}

	return d.toRuuviData(data)
}

type dataFormat6 struct {
	DataFormat  uint8
	Temperature int16
	Humidity    uint16
	Pressure    uint16
	PM25        uint16
	CO2         uint16
	VOCIndex    byte
	NOX         byte
	Luminosity  byte
	Reserved    byte
	Sequence    byte
	Flags       byte
	MAC         [3]byte
}

func (d dataFormat6) toRuuviData(rawData []byte) (RuuviData, error) {
	return RuuviData{
		DataFormat:  d.dataFormat(),
		Temperature: d.temperature(),
		Humidity:    d.humidity(),
		Pressure:    d.pressure(),
		PM25:        uint16(d.pm25()),
		CO2:         uint16(d.co2()),
		VOCIndex:    d.vocIndex(),
		NOX:         d.noxIndex(),
		Luminosity:  d.luminosity(),
		Sequence:    d.sequence(),
		MAC:         d.mac(),

		RAWData: rawData,
	}, d.validate()
}

func (d dataFormat6) validate() error {
	switch {
	case
		d.Humidity == 65535,
		d.Pressure == 65535:
		return ErrInvalidValues
	}

	return nil
}

func (d dataFormat6) dataFormat() uint8 {
	return d.DataFormat
}

func (d dataFormat6) temperature() float64 {
	return float64(d.Temperature) * 0.005
}

func (d dataFormat6) humidity() float64 {
	return float64(d.Humidity) * 0.0025
}

func (d dataFormat6) pressure() float64 {
	return float64(d.Pressure) + 50000
}

func (d dataFormat6) pm25() uint16 {
	return (d.PM25)
}

func (d dataFormat6) vocIndex() uint16 {
	// lsb from flags b6

	return uint16(d.VOCIndex) | ((uint16(d.Flags) & 0x40) << 2)
}
func (d dataFormat6) co2() uint16 {
	return d.CO2
}
func (d dataFormat6) noxIndex() uint16 {
	// lsb from flags b7
	return uint16(d.NOX) | ((uint16(d.Flags) & 0x80) << 1)
}

func (d dataFormat6) luminosity() byte {
	return d.Luminosity
}

func (d dataFormat6) sequence() uint16 {
	return uint16(d.Sequence)
}

func (d dataFormat6) mac() [6]byte {
	return [6]byte{0, 0, 0, d.MAC[0], d.MAC[1], d.MAC[2]}
}
