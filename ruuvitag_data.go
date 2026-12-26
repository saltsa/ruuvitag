package ruuvitag

type RuuviData struct {
	DataFormat   uint8   // 5
	Temperature  float64 // in 0.005 degrees
	Humidity     float64 // in 0.0025% (0-163.83% range, though realistically 0-100%)
	Pressure     float64 // in 1 Pa units, with offset of -50 000 Pa
	PM25         uint16
	CO2          uint16
	VOCIndex     uint16
	NOX          uint16
	Luminosity   byte
	Flags        byte
	Acceleration Acceleration // -32000 to 32000 (mG), however the sensor on RuuviTag supports only 16 G max
	Battery      uint16       // in mV. first 11 bits is the battery voltage
	TXPower      int8         // last 5 bits unsigned are the TX power (in 2dBm steps)
	Movement     uint8        // incremented by motion detection interrupts from accelerometer
	Sequence     uint16       // each time a measurement is taken, this is incremented by one, used for measurement de-duplication
	MAC          [6]byte      // 48bit MAC address

	RAWData []byte
}
