package organizer

import (
	"os"
	"path/filepath"
	"testing"

	"File-Organizer/config"
	"File-Organizer/internal/history"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func load(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestPlanOnlyTouchesTopLevelFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.pdf"), "x")
	write(t, filepath.Join(dir, "some-folder", "inner.csv"), "x") // must be ignored
	write(t, filepath.Join(dir, "movie.crdownload"), "x")         // must be skipped
	write(t, filepath.Join(dir, ".hidden"), "x")                  // must be skipped

	plan, err := BuildPlan(dir, load(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Moves) != 1 || filepath.Base(plan.Moves[0].Src) != "a.pdf" {
		t.Fatalf("expected only a.pdf to move, got %+v", plan.Moves)
	}
	if len(plan.Skipped) != 2 {
		t.Fatalf("expected 2 skipped files, got %v", plan.Skipped)
	}
}

func TestExecuteNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Documents", "a.pdf"), "old")
	write(t, filepath.Join(dir, "a.pdf"), "new")

	plan, err := BuildPlan(dir, load(t))
	if err != nil {
		t.Fatal(err)
	}
	done, failures := plan.Execute()
	if len(failures) != 0 || len(done) != 1 {
		t.Fatalf("done=%d failures=%v", len(done), failures)
	}

	old, _ := os.ReadFile(filepath.Join(dir, "Documents", "a.pdf"))
	if string(old) != "old" {
		t.Errorf("existing file was overwritten, now contains %q", old)
	}
	renamed, _ := os.ReadFile(filepath.Join(dir, "Documents", "a (1).pdf"))
	if string(renamed) != "new" {
		t.Errorf("new file should be a (1).pdf, got %q", renamed)
	}
}

func TestSameNameTwiceInOnePlan(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.pdf"), "1")
	write(t, filepath.Join(dir, "a.PDF"), "2")

	plan, err := BuildPlan(dir, load(t))
	if err != nil {
		t.Fatal(err)
	}
	done, failures := plan.Execute()
	if len(failures) != 0 || len(done) != 2 {
		t.Fatalf("done=%d failures=%v", len(done), failures)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "Documents"))
	if len(entries) != 2 {
		t.Errorf("expected 2 files in Documents, got %d", len(entries))
	}
}

func TestUndoRestoresEverything(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.pdf"), "1")
	write(t, filepath.Join(dir, "b.jpg"), "2")
	write(t, filepath.Join(dir, "Makefile"), "3")

	plan, err := BuildPlan(dir, load(t))
	if err != nil {
		t.Fatal(err)
	}
	done, _ := plan.Execute()

	entries := make([]history.Entry, len(done))
	for i, m := range done {
		entries[i] = history.Entry{Src: m.Src, Dst: m.Dst}
	}

	restored, left, errs := Undo(entries)
	if restored != 3 || len(left) != 0 || len(errs) != 0 {
		t.Fatalf("restored=%d left=%v errs=%v", restored, left, errs)
	}
	for _, name := range []string{"a.pdf", "b.jpg", "Makefile"} {
		if !exists(filepath.Join(dir, name)) {
			t.Errorf("%s was not restored", name)
		}
	}
	if exists(filepath.Join(dir, "Documents")) {
		t.Error("empty Documents folder should have been removed")
	}
}

func TestUndoDoesNotOverwriteNewFile(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.pdf"), "original")

	plan, _ := BuildPlan(dir, load(t))
	done, _ := plan.Execute()

	write(t, filepath.Join(dir, "a.pdf"), "newer")

	entries := []history.Entry{{Src: done[0].Src, Dst: done[0].Dst}}
	restored, left, errs := Undo(entries)

	if restored != 0 || len(left) != 1 || len(errs) != 1 {
		t.Fatalf("restored=%d left=%v errs=%v", restored, left, errs)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "a.pdf"))
	if string(got) != "newer" {
		t.Errorf("the newer file was overwritten, now contains %q", got)
	}
	if !exists(done[0].Dst) {
		t.Error("the organized copy should still be in Documents")
	}
}
