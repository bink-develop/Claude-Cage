// Package exepath resolves the running executable's path.
//
// macOS 26.5 regression: the Go runtime's sysargs walk can leave
// os.executablePath empty when __CF_USER_TEXT_ENCODING is present in the
// environment (always true for GUI-session children) and the binary lives
// outside /tmp-family directories. os.Executable() then fails with
// "cannot find executable path" for the whole process lifetime. Native
// launchers always invoke this binary with an absolute argv[0], so fall
// back to that before giving up.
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
	if p, ok := fromArgs(); ok {
		return p, nil
	}
	if _, err := os.Executable(); err != nil {
		return "", err
	}
	return "", os.ErrNotExist
}

func fromArgs() (string, bool) {
	if len(os.Args) == 0 || os.Args[0] == "" {
		return "", false
	}
	p := os.Args[0]
	if !filepath.IsAbs(p) {
		wd, err := os.Getwd()
		if err != nil {
			return "", false
		}
		p = filepath.Join(wd, p)
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return "", false
	}
	return p, true
}
