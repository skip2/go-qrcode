// go-qrcode
// Copyright 2014 Tom Harwood

package qrcode

import (
	"fmt"
	"testing"

	bitset "github.com/skip2/go-qrcode/bitset"
)

func TestBuildRegularSymbol(t *testing.T) {
	for k := 0; k <= 7; k++ {
		v := getQRCodeVersion(Low, 1)

		data := bitset.New()
		for i := 0; i < 26; i++ {
			data.AppendNumBools(8, false)
		}

		s, err := buildRegularSymbol(*v, k, data, false)

		if err != nil {
			fmt.Println(err.Error())
		} else {
			_ = s
			//fmt.Print(m.string())
		}
	}
}

func TestTimingPatternsStayBetweenFinderSeparators(t *testing.T) {
	for version := 1; version <= 40; version++ {
		size := 17 + 4*version
		m := regularSymbol{size: size, symbol: newSymbol(size, 0)}
		m.addTimingPatterns()

		// Coordinates 7 and size-8 belong to the finder separators.
		for i := 7; i <= size-8; i++ {
			separator := i == 7 || i == size-8
			if m.symbol.empty(i, 6) != separator || m.symbol.empty(6, i) != separator {
				t.Fatalf("version %d: unexpected timing pattern extent at %d", version, i)
			}
			if !separator && (m.symbol.get(i, 6) != (i%2 == 0) || m.symbol.get(6, i) != (i%2 == 0)) {
				t.Fatalf("version %d: unexpected timing pattern value at %d", version, i)
			}
		}
	}
}
