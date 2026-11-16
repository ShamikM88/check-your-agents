// Package guide generates docs/compatibility.md from the results files.
package guide

import "errors"

var errTodo = errors.New("not built")

// Generate returns the compatibility page for the repository at root.
func Generate(root string) (string, error) { return "", errTodo }

// Check compares the committed page with the generated one.
func Check(root string) ([]string, error) { return nil, errTodo }

// Write writes the generated page to docs/compatibility.md.
func Write(root string) error { return errTodo }
