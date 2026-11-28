package organizer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"File-Organizer/config"
)

type Move struct {
	Src      string
	Dst      string
	Category string
}

type Failure struct {
	Move Move
	Err  error
}

type Plan struct {
	Dir     string
	Moves   []Move
	Skipped []string
}

func BuildPlan(dir string, cfg *config.Config) (*Plan, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	plan := &Plan{Dir: dir}
	reserved := map[string]bool{} // destinations already claimed in this plan

	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}

		cat, skip := cfg.Classify(e.Name())
		if skip {
			plan.Skipped = append(plan.Skipped, e.Name())
			continue
		}

		dst := uniquePath(filepath.Join(dir, cat, e.Name()), reserved)
		reserved[dst] = true

		plan.Moves = append(plan.Moves, Move{
			Src:      filepath.Join(dir, e.Name()),
			Dst:      dst,
			Category: cat,
		})
	}
	return plan, nil
}

// Grouped returns the moves per category, plus the category names in sorted order.
func (p *Plan) Grouped() (map[string][]Move, []string) {
	groups := map[string][]Move{}
	for _, m := range p.Moves {
		groups[m.Category] = append(groups[m.Category], m)
	}
	names := make([]string, 0, len(groups))
	for n := range groups {
		names = append(names, n)
	}
	sort.Strings(names)
	return groups, names
}

func (p *Plan) Execute() (done []Move, failures []Failure) {
	for _, m := range p.Moves {
		if err := os.MkdirAll(filepath.Dir(m.Dst), 0o755); err != nil {
			failures = append(failures, Failure{m, err})
			continue
		}

		dst := m.Dst
		if _, err := os.Lstat(dst); err == nil {
			dst = uniquePath(dst, nil)
		}

		if err := os.Rename(m.Src, dst); err != nil {
			failures = append(failures, Failure{m, err})
			continue
		}
		m.Dst = dst
		done = append(done, m)
	}
	return done, failures
}

// uniquePath returns path, or "name (1).ext", "name (2).ext", ... if it is
// already taken on disk or reserved in the current plan.
func uniquePath(path string, reserved map[string]bool) string {
	taken := func(p string) bool {
		if reserved != nil && reserved[p] {
			return true
		}
		_, err := os.Lstat(p)
		return err == nil
	}

	if !taken(path) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; ; i++ {
		p := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if !taken(p) {
			return p
		}
	}
}
