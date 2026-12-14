// Package filestore stores private files on disk, one directory per user.
package filestore

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

// MaxPDFBytes is the largest accepted upload.
const MaxPDFBytes int64 = 50 << 20

var (
	ErrTooLarge = errors.New("filestore: file too large")
	ErrNotPDF   = errors.New("filestore: not a pdf")
	ErrBadPath  = errors.New("filestore: path escapes the upload directory")
)

// Store keeps files below Dir. Stored paths are relative to Dir and use forward slashes.
type Store struct {
	Dir      string
	MaxBytes int64 // zero means MaxPDFBytes
}

func (s Store) max() int64 {
	if s.MaxBytes > 0 {
		return s.MaxBytes
	}
	return MaxPDFBytes
}

// SavePDF streams r to a new randomly named file in the user's directory. Only the first
// bytes are checked in memory (the %PDF- magic); the rest goes straight to disk.
// It returns the relative path. On any error no file is left behind.
func (s Store) SavePDF(userID uuid.UUID, r io.Reader) (string, error) {
	br := bufio.NewReaderSize(r, 32<<10)
	head, err := br.Peek(5)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if string(head) != "%PDF-" {
		return "", ErrNotPDF
	}

	return s.save(userID, ".pdf", br)
}

// SaveMP3 stores audio produced by the podcast encoder.
func (s Store) SaveMP3(userID uuid.UUID, r io.Reader) (string, error) {
	return s.save(userID, ".mp3", r)
}

func (s Store) save(userID uuid.UUID, extension string, r io.Reader) (string, error) {
	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	rel := path.Join(userID.String(), hex.EncodeToString(rnd[:])+extension)
	full := filepath.Join(s.Dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return "", fmt.Errorf("create upload dir: %w", err)
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create upload: %w", err)
	}
	n, err := io.Copy(f, io.LimitReader(r, s.max()+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > s.max() {
		err = ErrTooLarge
	}
	if err != nil {
		_ = os.Remove(full)
		return "", err
	}
	return rel, nil
}

// Path resolves a stored relative path, refusing anything that leaves Dir.
func (s Store) Path(rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if rel == "" || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", ErrBadPath
	}
	return filepath.Join(s.Dir, clean), nil
}

// Remove deletes stored files, ignoring missing ones. It returns the first real error.
func (s Store) Remove(rels ...string) error {
	var first error
	for _, rel := range rels {
		p, err := s.Path(rel)
		if err == nil {
			err = os.Remove(p)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) && first == nil {
			first = err
		}
	}
	return first
}
