package entry

import (
	"fmt"
	"strings"
)

// Protocol is a ledger protocol version the kit knows how to check.
type Protocol string

const (
	// Protocol01 is protocol 0.1, the version every check implements.
	Protocol01 Protocol = "0.1"
	// Protocol02 is protocol 0.2. No check branches on it yet: the 0.2
	// rules arrive with #67 and #68.
	Protocol02 Protocol = "0.2"
)

// ParseProtocol reads a protocol version: 0.1 or 0.2. Anything else,
// including an empty value, is an error that names the value.
func ParseProtocol(s string) (Protocol, error) {
	switch v := strings.TrimSpace(s); v {
	case string(Protocol01):
		return Protocol01, nil
	case string(Protocol02):
		return Protocol02, nil
	default:
		return "", fmt.Errorf("unknown protocol version %q: want 0.1 or 0.2", v)
	}
}
