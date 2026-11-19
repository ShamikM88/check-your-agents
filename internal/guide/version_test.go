package guide

import (
	"testing"

	"github.com/ShamikM88/check-your-agents/internal/results"
)

// A run's version is shown next to its model when the product shows one
// (#40, CL-16: no run has a version yet, so nothing tested this).
func TestGuide_ModelLabelShowsVersion(t *testing.T) {
	v, empty := "1.2", ""
	for _, c := range []struct {
		run  results.Run
		want string
	}{
		{results.Run{Model: "m"}, "m"},
		{results.Run{Model: "m", Version: &v}, "m, 1.2"},
		{results.Run{Model: "m", Version: &empty}, "m"},
	} {
		if got := modelLabel(c.run); got != c.want {
			t.Errorf("modelLabel(%+v) = %q, want %q", c.run, got, c.want)
		}
	}
}
