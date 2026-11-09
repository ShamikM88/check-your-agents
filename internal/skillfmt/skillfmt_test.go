package skillfmt

import (
	"path/filepath"
	"strings"
	"testing"
)

const name64 = "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e5f6"

var (
	validDir   = filepath.Join("..", "..", "testdata", "skillfmt", "valid")
	invalidDir = filepath.Join("..", "..", "testdata", "skillfmt", "invalid")
)

func checkValid(t *testing.T, name string) {
	t.Helper()
	if problems := CheckDir(filepath.Join(validDir, name)); len(problems) != 0 {
		t.Errorf("expected %s to pass, got:\n%s", name, strings.Join(problems, "\n"))
	}
}

func checkInvalid(t *testing.T, name, rule string) {
	t.Helper()
	problems := CheckDir(filepath.Join(invalidDir, name))
	found := false
	for _, p := range problems {
		if strings.HasPrefix(p, rule+":") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected %s to fail with rule %s, got %v", name, rule, problems)
	}
}

func TestSkill_S1_SkillMdPresent(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s1-ok") })
	t.Run("fail when absent", func(t *testing.T) { checkInvalid(t, "s1-missing-skillmd", "S1") })
	t.Run("fail when lowercase (D3)", func(t *testing.T) { checkInvalid(t, "s1-lowercase-skillmd", "S1") })
}

func TestSkill_S2_Frontmatter(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s2-ok") })
	t.Run("fail without frontmatter", func(t *testing.T) { checkInvalid(t, "s2-no-frontmatter", "S2") })
	t.Run("fail when unclosed", func(t *testing.T) { checkInvalid(t, "s2-unclosed-frontmatter", "S2") })
	t.Run("fail when not a mapping", func(t *testing.T) { checkInvalid(t, "s2-non-mapping", "S2") })
}

func TestSkill_S3_NameLowercase(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s3-ok") })
	t.Run("fail on uppercase", func(t *testing.T) { checkInvalid(t, "s3-uppercase", "S3") })
}

func TestSkill_S4_NameLength(t *testing.T) {
	t.Run("pass at 64 characters", func(t *testing.T) { checkValid(t, name64) })
	t.Run("fail at 65 characters", func(t *testing.T) { checkInvalid(t, "s4-65-characters", "S4") })
}

func TestSkill_S5_NameCharacters(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s5-ok") })
	t.Run("fail on underscore", func(t *testing.T) { checkInvalid(t, "s5-underscore", "S5") })
	t.Run("fail on non-ASCII (D1)", func(t *testing.T) { checkInvalid(t, "s5-unicode", "S5") })
}

func TestSkill_S6_NameHyphenEnds(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s6-ok") })
	t.Run("fail on leading hyphen", func(t *testing.T) { checkInvalid(t, "s6-leading-hyphen", "S6") })
	t.Run("fail on trailing hyphen", func(t *testing.T) { checkInvalid(t, "s6-trailing-hyphen", "S6") })
}

func TestSkill_S7_ConsecutiveHyphens(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s7-ok") })
	t.Run("fail", func(t *testing.T) { checkInvalid(t, "s7-double-hyphen", "S7") })
}

func TestSkill_S8_NameMatchesDirectory(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s8-ok") })
	t.Run("fail on mismatch", func(t *testing.T) { checkInvalid(t, "s8-dir-mismatch", "S8") })
}

func TestSkill_S9_DescriptionRequired(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s9-ok") })
	t.Run("fail when missing", func(t *testing.T) { checkInvalid(t, "s9-missing-description", "S9") })
}

func TestSkill_S10_DescriptionLength(t *testing.T) {
	t.Run("pass at 1024 characters", func(t *testing.T) { checkValid(t, "s10-ok-1024-characters") })
	t.Run("fail at 1025 characters", func(t *testing.T) { checkInvalid(t, "s10-1025-characters", "S10") })
}

func TestSkill_S13_License(t *testing.T) {
	t.Run("pass", func(t *testing.T) { checkValid(t, "s13-ok-license") })
	t.Run("fail when empty", func(t *testing.T) { checkInvalid(t, "s13-empty-license", "S13") })
}

func TestSkill_S14_Compatibility(t *testing.T) {
	t.Run("pass at 500 characters", func(t *testing.T) { checkValid(t, "s14-ok-500-characters") })
	t.Run("fail when empty (D4)", func(t *testing.T) { checkInvalid(t, "s14-empty", "S14") })
	t.Run("fail at 501 characters", func(t *testing.T) { checkInvalid(t, "s14-501-characters", "S14") })
}

func TestSkill_S15_Metadata(t *testing.T) {
	t.Run("pass with string values", func(t *testing.T) { checkValid(t, "s15-ok-metadata") })
	t.Run("fail on non-string values", func(t *testing.T) { checkInvalid(t, "s15-non-string-metadata", "S15") })
}

func TestSkill_S16_FieldWhitelist(t *testing.T) {
	t.Run("pass with allowed-tools", func(t *testing.T) { checkValid(t, "s16-ok-allowed-tools") })
	t.Run("fail on an unknown field", func(t *testing.T) { checkInvalid(t, "s16-unknown-field", "S16") })
}
