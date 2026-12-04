//go:build !linux

package store

import "os"

func unlockPreferences(f *os.File) { _ = f.Close() }
func lockPreferences(dir *os.File, write bool) (*os.File, error) {
	return lockPortable(dir, ".preferences.lock", write)
}
