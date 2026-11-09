// Package skillfmt checks that a skill directory meets the Agent Skills
// format: rules S1 to S10 and S14 are required, S13/S15/S16 are accepted
// fields, and recommendations (S11, S12, S17 to S20) are not failures.
//
// Decisions taken in the plan for #5:
//
//   - D1: names are ASCII-only ("Lowercase letters, numbers, and hyphens
//     only"). The reference validator also accepts Unicode lowercase names.
//   - D2: lengths count Unicode code points.
//   - D3: the file must be named SKILL.md exactly; a lowercase skill.md fails.
//   - D4: an empty compatibility fails ("Must be 1-500 characters if
//     provided"). The reference validator passes it.
package skillfmt

// CheckDir checks one skill directory and returns one problem string per
// violated rule, each prefixed with its rule ID (for example "S7:"). An empty
// slice means the skill passes.
func CheckDir(dir string) []string {
	return nil // TODO: implement (build commit)
}
