package main

import (
	"os"
	"testing"
)

// chdir switches the working directory for the duration of the test and
// restores it afterwards, so loadOperations's relative "sample_data/..."
// path can be pointed at fixtures without touching the real sample data.
func chdir(t *testing.T, dir string) {
	t.Helper()

	original, err := os.Getwd()

	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("failed to chdir to %s: %v", dir, err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(original); err != nil {
			t.Fatalf("failed to restore working directory: %v", err)
		}
	})
}
