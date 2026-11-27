// Package exepath resolves the running executable's path with an argv[0]
// fallback.
//
// macOS 26.5 regression: the Go runtime (1.26/1.27 series) can leave
// os.executablePath empty for the whole process lifetime when
// __CF_USER_TEXT_ENCODING is present in the environment (always true for
// GUI-session children) and the binary lives outside /tmp-family
// directories. os.Executable() then keeps failing with "cannot find
// executable path". Lima's host-side launcher (cloned by Cage) runs as such
// a child, so fall back to argv[0], which callers always pass absolute.
package exepath

import (
	"os"
	"path/filepath"
)

// Executable returns the absolute path of the running executable, preferring
// os.Executable() and falling back to os.Args[0] when the runtime could not
// resolve it.
func Executable() (string, error) {
	if p, err := os.Executable(); err == nil && filepath.IsAbs(p) {
		return p, nil
	}
	if len(os.Args) > 0 && os.Args[0] != "" {
		p := os.Args[0]
		if !filepath.IsAbs(p) {
			wd, err := os.Getwd()
			if err != nil {
				return "", err
			}
			p = filepath.Join(wd, p)
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	if _, err := os.Executable(); err != nil {
		return "", err
	}
	return "", os.ErrNotExist
}
