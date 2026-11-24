package entry

import (
	"strconv"
	"strings"
	"testing"
)

// ParseProtocol accepts the two versions the kit knows and refuses any
// other value by name, the empty value included (#66).
func TestParseProtocol(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Protocol
	}{
		{"0.1", Protocol01},
		{"0.2", Protocol02},
		{" 0.2 ", Protocol02},
	} {
		got, err := ParseProtocol(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ParseProtocol(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
	for _, in := range []string{"0.9", "0.2.0", "", "one"} {
		if _, err := ParseProtocol(in); err == nil || !strings.Contains(err.Error(), strconv.Quote(in)) {
			t.Errorf("ParseProtocol(%q): want an error naming the value, got %v", in, err)
		}
	}
}
