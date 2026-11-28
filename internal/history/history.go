package history

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrNone = errors.New("no history")

type Entry struct {
	Src string `json:"src"`
	Dst string `json:"dst"`
}

type Record struct {
	Time  time.Time `json:"time"`
	Dir   string    `json:"dir"`
	Moves []Entry   `json:"moves"`
}

func dirPath() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(base, "file-organizer", "history")
	return d, os.MkdirAll(d, 0o755)
}

func Save(rec Record) error {
	d, err := dirPath()
	if err != nil {
		return err
	}
	name := "run-" + rec.Time.Format("20060102-150405.000000") + ".json"
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, name), b, 0o644)
}

func Latest() (Record, string, error) {
	d, err := dirPath()
	if err != nil {
		return Record{}, "", err
	}
	entries, err := os.ReadDir(d)
	if err != nil {
		return Record{}, "", err
	}

	var names []string
	for _, e := range entries {
		n := e.Name()
		if !e.IsDir() && strings.HasPrefix(n, "run-") && strings.HasSuffix(n, ".json") {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return Record{}, "", ErrNone
	}
	sort.Strings(names)

	path := filepath.Join(d, names[len(names)-1])
	b, err := os.ReadFile(path)
	if err != nil {
		return Record{}, "", err
	}
	var rec Record
	if err := json.Unmarshal(b, &rec); err != nil {
		return Record{}, "", err
	}
	return rec, path, nil
}

func Update(path string, rec Record) error {
	if len(rec.Moves) == 0 {
		return os.Remove(path)
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
