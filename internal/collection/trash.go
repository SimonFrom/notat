package collection

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Trash moves the note or folder at path to the desktop trash
// ($XDG_DATA_HOME/Trash, normally ~/.local/share/Trash), following the
// freedesktop.org trash spec so it can be restored from a file manager.
func Trash(path string) error {
	dir, err := trashDir()
	if err != nil {
		return err
	}
	return trashTo(path, dir, time.Now())
}

func trashDir() (string, error) {
	if dataHome := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dataHome) {
		return filepath.Join(dataHome, "Trash"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find trash: %w", err)
	}
	return filepath.Join(home, ".local", "share", "Trash"), nil
}

func trashTo(path, trash string, now time.Time) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(abs); err != nil {
		return err
	}
	filesDir := filepath.Join(trash, "files")
	infoDir := filepath.Join(trash, "info")
	for _, d := range []string{filesDir, infoDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create trash: %w", err)
		}
	}

	// Reserve a unique name by creating its .trashinfo file first.
	info := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n",
		(&url.URL{Path: abs}).EscapedPath(), now.Format("2006-01-02T15:04:05"))
	base := filepath.Base(abs)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	name := base
	var infoPath string
	for i := 2; ; i++ {
		infoPath = filepath.Join(infoDir, name+".trashinfo")
		f, err := os.OpenFile(infoPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, werr := f.WriteString(info)
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				os.Remove(infoPath)
				return fmt.Errorf("write trash info: %w", werr)
			}
			break
		}
		if !errors.Is(err, os.ErrExist) {
			return fmt.Errorf("write trash info: %w", err)
		}
		name = fmt.Sprintf("%s %d%s", stem, i, ext)
	}

	if err := os.Rename(abs, filepath.Join(filesDir, name)); err != nil {
		os.Remove(infoPath)
		return fmt.Errorf("move to trash: %w", err)
	}
	return nil
}
