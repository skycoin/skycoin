package config

import (
	"strings"
	"testing"
)

// newcoin config prints this file, so it must document data_directory.
func TestFiberTomlDocumentsDataDirectory(t *testing.T) {
	data, err := FS.ReadFile(FiberToml)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# data_directory = ") {
		t.Fatal("fiber.toml does not show the data_directory key")
	}
}
