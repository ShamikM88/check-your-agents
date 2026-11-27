package main

import (
	"strings"
	"testing"
)

func TestRegradeCommandRequiresSetAndRunsDirectory(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"R2"},
		{"R2", "runs", "--protocol"},
		{"R2", "runs", "--protocol", "0.3"},
		{"R2", "runs", "--unknown"},
	} {
		if _, err := runRegrade(args); err == nil {
			t.Errorf("runRegrade(%q): want usage or option error", args)
		}
	}
}

func TestRegradeCommandRejectsRepeatedProtocolAndWriteFlags(t *testing.T) {
	for _, args := range [][]string{
		{"R2", "runs", "--write", "--write"},
		{"R2", "runs", "--protocol", "0.2", "--protocol", "0.1"},
	} {
		_, err := runRegrade(args)
		if err == nil || !strings.Contains(err.Error(), "only once") {
			t.Errorf("runRegrade(%q): want duplicate-flag error, got %v", args, err)
		}
	}
}
