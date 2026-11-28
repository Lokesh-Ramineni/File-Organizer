package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed categories.yaml
var defaultYAML []byte

type Config struct {
	Categories map[string][]string `yaml:"categories"`
	Ignore     struct {
		Extensions []string `yaml:"extensions"`
		Names      []string `yaml:"names"`
	} `yaml:"ignore"`
	Default string `yaml:"default"`

	Warnings []string `yaml:"-"`

	extToCat   map[string]string
	ignoreExt  map[string]bool
	ignoreName map[string]bool
}

func Load(path string) (*Config, error) {
	data := defaultYAML
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("cannot read config %q: %w", path, err)
		}
		data = b
	}

	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	if c.Default == "" {
		c.Default = "Others"
	}
	if err := c.build(); err != nil {
		return nil, err
	}
	return &c, nil
}

func normExt(e string) string {
	e = strings.ToLower(strings.TrimSpace(e))
	if e != "" && !strings.HasPrefix(e, ".") {
		e = "." + e
	}
	return e
}

func validFolderName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

func (c *Config) build() error {
	c.extToCat = map[string]string{}
	c.ignoreExt = map[string]bool{}
	c.ignoreName = map[string]bool{}

	if !validFolderName(c.Default) {
		return fmt.Errorf("invalid default category %q", c.Default)
	}

	cats := make([]string, 0, len(c.Categories))
	for cat := range c.Categories {
		cats = append(cats, cat)
	}
	sort.Strings(cats)

	for _, cat := range cats {
		if !validFolderName(cat) {
			return fmt.Errorf("invalid category name %q", cat)
		}
		for _, e := range c.Categories[cat] {
			e = normExt(e)
			if prev, dup := c.extToCat[e]; dup {
				c.Warnings = append(c.Warnings,
					fmt.Sprintf("extension %s is in both %s and %s, using %s", e, prev, cat, prev))
				continue
			}
			c.extToCat[e] = cat
		}
	}

	for _, e := range c.Ignore.Extensions {
		c.ignoreExt[normExt(e)] = true
	}
	for _, n := range c.Ignore.Names {
		c.ignoreName[strings.ToLower(strings.TrimSpace(n))] = true
	}
	return nil
}

func (c *Config) Classify(name string) (category string, skip bool) {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, ".") || c.ignoreName[lower] {
		return "", true
	}
	ext := filepath.Ext(lower)
	if c.ignoreExt[ext] {
		return "", true
	}
	if cat, ok := c.extToCat[ext]; ok {
		return cat, false
	}
	return c.Default, false
}
