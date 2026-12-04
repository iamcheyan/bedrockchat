//go:build !linux

package store

import (
	"errors"
	"path/filepath"
)

func requireDedicatedRoot(s Store) error {
	abs, err := filepath.Abs(s.Root)
	if err != nil {
		return err
	}
	clean := filepath.Clean(s.Root)
	if s.Root == "" || abs == "/" || clean == "." || clean == ".." {
		return errors.New("history requires a dedicated directory")
	}
	return nil
}
