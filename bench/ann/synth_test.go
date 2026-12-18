package ann

import (
	"encoding/binary"
	"testing"
)

// TestSynthHashes pins Synth's rows to the bit: the CI recall set's 10,200
// rows of 32 values and 1,000 rows of 100 values, as Synth gave them before
// it scaled its rows with vec.Normalize.
func TestSynthHashes(t *testing.T) {
	for _, c := range []struct {
		rows, dim int
		seed      uint64
		want      string
	}{
		{10200, 32, 1, "bf62b73e658566c1f413356438f8882a641a7553532007c8e69464d8064af371"},
		{1000, 100, 7, "0d47f6753554cfc2164f66b9fbecfebb92a9328ca8406b00ee22b8b9a42aa804"},
	} {
		m := Synth(c.rows, c.dim, c.seed)
		b, err := binary.Append(nil, binary.LittleEndian, m.Data)
		if err != nil {
			t.Fatal(err)
		}
		if got := sha256Hex(b); got != c.want {
			t.Errorf("Synth(%d, %d, %d): SHA-256 %s, want %s", c.rows, c.dim, c.seed, got, c.want)
		}
	}
}
