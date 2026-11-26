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
	// Protocol02 is protocol 0.2. The entries check applies its rules (#67);
	// the lifecycle check and the audit apply theirs with #68.
	Protocol02 Protocol = "0.2"
)

// Effective is the version a check applies: the zero value, "", is protocol
// 0.1, so an Options value built without a version checks as 0.1 (CG70-2).
func (p Protocol) Effective() Protocol {
	if p == "" {
		return Protocol01
	}
	return p
}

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
