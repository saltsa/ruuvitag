package ruuvitag

import (
	"testing"
)

func TestVoc(t *testing.T) {
	//0bXVXX XXXX

	src := dataFormat6{
		Flags:    0b0100_0000,
		VOCIndex: 252,
	}
	rd, err := src.toRuuviData(nil)
	if err != nil {
		t.Fatalf("toruuvidata failed: %s", err)
	}

	expect := uint16(252) | 1<<8
	if foo := rd.VOCIndex; foo != expect {
		t.Fatalf("got %x, expected %x", foo, expect)
	}
}

func TestNox(t *testing.T) {
	// 0bVXXX XXXX
	src := dataFormat6{
		Flags: 0b1000_0000,
		NOX:   252,
	}

	rd, err := src.toRuuviData(nil)
	if err != nil {
		t.Fatalf("toruuvidata failed: %s", err)
	}
	expect := uint16(252) | 1<<8
	if foo := rd.NOX; foo != expect {
		t.Fatalf("got %x, expected %x", foo, expect)
	}

}
