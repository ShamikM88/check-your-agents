// Package links checks that every relative link in README.md, docs/** and
// skills/** resolves to a file in the repository.
package links

// CheckTree walks README.md, docs/ and skills/ under root and returns one
// problem string per link that does not resolve. http(s) links, mailto links
// and in-page anchors are skipped, and (../)+issues/N and (../)+pull/N are
// allowed as GitHub-only links.
func CheckTree(root string) []string {
	return nil // TODO: implement (build commit)
}
