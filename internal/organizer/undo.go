package organizer

import (
	"fmt"
	"os"
	"path/filepath"

	"File-Organizer/internal/history"
)

func Undo(moves []history.Entry) (restored int, left []history.Entry, errs []error) {
	for i := len(moves) - 1; i >= 0; i-- {
		m := moves[i]

		if _, err := os.Lstat(m.Dst); err != nil {
			errs = append(errs, fmt.Errorf("%s: no longer in the category folder, skipped", filepath.Base(m.Dst)))
			continue // nothing to restore, so drop it from the record
		}
		if _, err := os.Lstat(m.Src); err == nil {
			errs = append(errs, fmt.Errorf("%s: a file with that name already exists in the original folder", filepath.Base(m.Src)))
			left = append(left, m)
			continue
		}
		if err := os.Rename(m.Dst, m.Src); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(m.Dst), err))
			left = append(left, m)
			continue
		}
		restored++

		// remove the category folder if it is now empty (fails safely if not)
		_ = os.Remove(filepath.Dir(m.Dst))
	}
	return restored, left, errs
}
