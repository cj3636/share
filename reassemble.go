package main

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// reassembleFile streams all chunk-*.gz in order into w after decompressing.
func reassembleFile(dir string, w io.Writer) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var chunks []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "chunk-") && strings.HasSuffix(name, ".gz") {
			chunks = append(chunks, filepath.Join(dir, name))
		}
	}
	sort.Strings(chunks)
	for _, c := range chunks {
		f, err := os.Open(c)
		if err != nil {
			return err
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := io.Copy(w, gz); err != nil {
			gz.Close(); f.Close()
			return err
		}
		gz.Close(); f.Close()
	}
	return nil
}
