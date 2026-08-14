package core

import "testing"

func TestIsValidRelativePathAllowsDoubleDotsInsideFileName(t *testing.T) {
	for _, path := range []string{"report..txt", "dir/name..backup"} {
		if !isValidRelativePath(path) {
			t.Errorf("isValidRelativePath(%q) = false, want true", path)
		}
	}
}

func TestIsValidRelativePathRejectsTraversal(t *testing.T) {
	for _, path := range []string{"..", "../file.txt"} {
		if isValidRelativePath(path) {
			t.Errorf("isValidRelativePath(%q) = true, want false", path)
		}
	}
}
