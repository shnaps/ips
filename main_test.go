package main

import (
	"bufio"
	"strings"
	"testing"
)

func testCountIpsWithInput(t *testing.T, input string, wantUnique, wantTotal uint64) {
	scanner := bufio.NewScanner(strings.NewReader(input))
	bits := make([]uint64, (1<<32+63)/64)
	uc, tp, _ := countIps(scanner, bits, 0, 0)
	if uc != wantUnique {
		t.Errorf("unique count = %d; want %d", uc, wantUnique)
	}
	if tp != wantTotal {
		t.Errorf("total parsed = %d; want %d", tp, wantTotal)
	}
}

func TestCountIps(t *testing.T) {
	testCases := []struct {
		name            string
		input           string
		wantUnique      uint64
		wantTotalParsed uint64
	}{
		{
			"Simple",
			"192.168.1.1\n10.0.0.1\n192.168.1.1\n",
			2, 3,
		},
		{
			"All duplicates",
			"1.1.1.1\n1.1.1.1\n1.1.1.1\n",
			1, 3,
		},
		{
			"Empty input",
			"",
			0, 0,
		},
		{
			"Actual test file",
			"145.67.23.4\n8.34.5.23\n89.54.3.124\n89.54.3.124\n3.45.71.5\n0.0.0.0\n1.1.1.1\n255.255.255.255",
			7, 8,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testCountIpsWithInput(t, tc.input, tc.wantUnique, tc.wantTotalParsed)
		})
	}
}
