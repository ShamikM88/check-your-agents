// Package scan looks for data that must not be committed: e-mail addresses,
// tokens, user-name paths, and deny-listed terms.
//
// A built-in allowlist covers the synthetic placeholder example/app and
// attribution addresses ending @users.noreply.github.com.
package scan

// ScanPaths reads each file and returns one problem string per finding. The
// denylist holds one term per line, matched case-insensitively as a substring;
// it may be empty.
func ScanPaths(paths []string, denylist []string) []string {
	return nil // TODO: implement (build commit)
}
