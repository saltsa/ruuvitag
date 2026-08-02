package ruuvitag

import "bytes"

var manufacturerFormatV6 = []byte{0x99, 0x04, 0x06}

type Formatv6 struct {
	DataFormat   uint8        // 5
	Temperature  float64      // in 0.005 degrees
	Humidity     float64      // in 0.0025% (0-163.83% range, though realistically 0-100%)
	Pressure     uint32       // in 1 Pa units, with offset of -50 000 Pa
	Acceleration Acceleration // -32000 to 32000 (mG), however the sensor on RuuviTag supports only 16 G max
	Battery      uint16       // in mV. first 11 bits is the battery voltage
	TXPower      int8         // last 5 bits unsigned are the TX power (in 2dBm steps)
	Movement     uint8        // incremented by motion detection interrupts from accelerometer
	Sequence     uint16       // each time a measurement is taken, this is incremented by one, used for measurement de-duplication
	MAC          [6]byte      // 48bit MAC address
}

// IsRAWv2 tests wether the byte slice data begins with the prefix 0x99 0x4 0x5
func IsFormatv6(data []byte) bool {
	return bytes.HasPrefix(data, manufacturerFormatV6)
}

func ParseFormatv6(data []byte) (Formatv6, error) {
	if len(data) != 26 {
		return Formatv6{}, ErrDataLength
	}

	if !bytes.HasPrefix(data, manufacturerID) {
		return Formatv6{}, ErrManufacturerID
	}

	var d dataFormat6

	r := bytes.NewReader(data[2:26])

	if err := readBigEndianBinary(r, &d); err != nil {
		return Formatv6{}, err
	}

	return d.toFormatv6()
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

func (d dataFormat6) toFormatv6() (Formatv6, error) {
	return Formatv6{
		DataFormat:  d.dataFormat(),
		Temperature: d.temperature(),
		Humidity:    d.humidity(),
		Pressure:    d.pressure(),
		Sequence:    d.sequence(),
		MAC:         d.mac(),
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

func (d dataFormat6) pressure() uint32 {
	return uint32(d.Pressure) + 50000
}

func (d dataFormat6) sequence() uint16 {
	return uint16(d.Sequence)
}

func (d dataFormat6) mac() [6]byte {
	return [6]byte{0, 0, 0, d.MAC[0], d.MAC[1], d.MAC[2]}
}
