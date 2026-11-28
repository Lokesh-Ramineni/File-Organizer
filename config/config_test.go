package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClassify(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		cat  string
		skip bool
	}{
		{"a.pdf", "Documents", false},
		{"PHOTO.JPG", "Images", false}, // uppercase extension
		{"notebook.ipynb", "Code", false},
		{"backup.tar.gz", "Archives", false}, // double extension
		{"Makefile", "Others", false},        // no extension
		{"weird.xyz", "Others", false},       // unknown extension
		{"movie.crdownload", "", true},       // unfinished download
		{".bashrc", "", true},                // hidden file
		{"Thumbs.db", "", true},              // ignored name, any case
	}

	for _, c := range cases {
		cat, skip := cfg.Classify(c.name)
		if cat != c.cat || skip != c.skip {
			t.Errorf("Classify(%q) = (%q, %v), want (%q, %v)", c.name, cat, skip, c.cat, c.skip)
		}
	}
}

func TestRejectsUnsafeCategoryName(t *testing.T) {
	yaml := "categories:\n  ../evil: [.pdf]\ndefault: Others\n"
	path := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected an error for category name ../evil")
	}
}

func TestEmbeddedConfigNotEmpty(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Categories) == 0 {
		t.Fatalf("categories.yaml loaded 0 categories (embedded file is %d bytes)", len(defaultYAML))
	}
}
