package config

import (
	"path/filepath"
	"testing"
)

func TestExampleConfigsLoad(t *testing.T) {
	paths, err := filepath.Glob("../../examples/node*/node*.yaml")
	if err != nil || len(paths) != 3 {
		t.Fatalf("found %d example configs, error %v", len(paths), err)
	}
	for _, path := range paths {
		if _, err := Load(path); err != nil {
			t.Error(err)
		}
	}
}
