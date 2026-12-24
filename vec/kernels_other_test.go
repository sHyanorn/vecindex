//go:build !linux

package vec

import "testing"

func TestRowsBeyond4GB(t *testing.T) {
	t.Skip("NOT TESTED HERE: rows beyond 4 GB, which this test reaches on Linux alone, by a mapping without memory behind it")
}
