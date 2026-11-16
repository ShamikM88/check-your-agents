// Package skillgrade grades the output tables of the companion skills
// (collect-reviews, verify-claims) against an answer key.
package skillgrade

import "fmt"

// Grade returns every way the reply's table differs from the key.
func Grade(skill string, key []byte, reply string) ([]string, error) {
	return nil, fmt.Errorf("not built")
}
