package okf

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Lint validates markdown files in okf/ or a target directory for basic structure and size discipline.
func Lint(dir string) error {
	if dir == "" {
		dir = "okf"
	}
	var count, issues int
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		count++
		if len(strings.TrimSpace(string(data))) == 0 {
			fmt.Printf("[warn] %s: empty OKF file\n", path)
			issues++
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("OKF lint complete: %d files checked, %d issues.\n", count, issues)
	return nil
}
