package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"time"

	"github.com/spf13/cobra"

	"File-Organizer/config"
	"File-Organizer/internal/history"
	"File-Organizer/internal/organizer"
	"File-Organizer/internal/ui"
	"File-Organizer/scanner"
)

var (
	dir        string
	configPath string
	dryRun     bool
	// recursive  bool
	yes       bool
	allDrives bool
)

var rootCmd = &cobra.Command{
	Use:   "organizer",
	Short: "Organize files into folders by extension",
	Long:  "File Organizer sorts the files in a directory into category folders (Images, Documents, ...) based on their extension.",
	RunE:  run,
}

func run(cmd *cobra.Command, args []string) error {
	ui.Banner()

	target := dir

	if !cmd.Flags().Changed("dir") {
		ui.Info("Scanning for folders...")
		folders := scanner.ScanFolders(scanner.Roots(allDrives))
		if len(folders) == 0 {
			return fmt.Errorf("no folders found, use --dir to choose one")
		}
		picked, err := ui.PickFolder(folders)
		if err != nil {
			return err
		}
		target = picked
	}

	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("cannot access %q: %w", abs, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%q is not a directory", abs)
	}
	if filepath.Dir(abs) == abs {
		return fmt.Errorf("refusing to organize a filesystem root")
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	for _, w := range cfg.Warnings {
		ui.Warn(w)
	}
	// if recursive {
	// 	ui.Warn("--recursive is not implemented yet, only top-level files are organized")
	// }

	mode := "live"
	if dryRun {
		mode = "dry-run (no files will be moved)"
	}
	cfgLabel := configPath
	if cfgLabel == "" {
		cfgLabel = "built-in defaults"
	}

	display := abs
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(abs, home) {
		display = "~" + strings.TrimPrefix(abs, home)
	}

	fmt.Println()
	ui.Box(
		ui.KV("Folder", display),
		ui.KV("Mode", mode),
		// ui.KV("Recursive", fmt.Sprint(recursive)),
		ui.KV("Config", cfgLabel),
	)
	fmt.Println()

	plan, err := organizer.BuildPlan(abs, cfg)
	if err != nil {
		return err
	}
	if len(plan.Moves) == 0 {
		ui.Info("Nothing to organize in this folder.")
		return nil
	}

	printPlan(plan, dryRun)
	fmt.Println()

	if dryRun {
		ui.Info("Dry run: no files were moved.")
		return nil
	}

	if !yes {
		ok, err := ui.Confirm(fmt.Sprintf("Move %d files?", len(plan.Moves)))
		if err != nil {
			return err
		}
		if !ok {
			ui.Warn("Aborted, nothing was moved.")
			return nil
		}
	}

	done, failures := plan.Execute()

	if len(done) > 0 {
		entries := make([]history.Entry, len(done))
		for i, m := range done {
			entries[i] = history.Entry{Src: m.Src, Dst: m.Dst}
		}
		rec := history.Record{Time: time.Now(), Dir: abs, Moves: entries}
		if err := history.Save(rec); err != nil {
			ui.Warn("could not save undo history: " + err.Error())
		}
	}

	moved := len(done)
	for _, f := range failures {
		ui.Error(fmt.Sprintf("%s: %v", filepath.Base(f.Move.Src), f.Err))
	}
	ui.Success(fmt.Sprintf("Moved %d of %d files", moved, len(plan.Moves)))

	if len(plan.Skipped) > 0 {
		ui.Info(fmt.Sprintf("%d files left in place (hidden or temporary):", len(plan.Skipped)))
		for _, n := range plan.Skipped {
			fmt.Printf("    %s\n", n)
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%d files could not be moved", len(failures))
	}
	return nil
}

func printPlan(plan *organizer.Plan, full bool) {
	groups, names := plan.Grouped()
	for _, cat := range names {
		moves := groups[cat]
		ui.Info(fmt.Sprintf("%s/  (%d)", cat, len(moves)))

		limit := len(moves)
		if !full && limit > 5 {
			limit = 5
		}
		for _, m := range moves[:limit] {
			fmt.Printf("    %s\n", filepath.Base(m.Dst))
		}
		if limit < len(moves) {
			fmt.Printf("    ... and %d more\n", len(moves)-limit)
		}
	}
}

var undoCmd = &cobra.Command{
	Use:   "undo",
	Short: "Undo the most recent organize run",
	RunE:  runUndo,
}

func runUndo(cmd *cobra.Command, args []string) error {
	ui.Banner()

	rec, path, err := history.Latest()
	if errors.Is(err, history.ErrNone) {
		ui.Info("Nothing to undo.")
		return nil
	}
	if err != nil {
		return err
	}

	ui.Box(
		ui.KV("Run", rec.Time.Local().Format("2006-01-02 15:04:05")),
		ui.KV("Folder", rec.Dir),
		ui.KV("Files", fmt.Sprint(len(rec.Moves))),
	)
	fmt.Println()

	if !yes {
		ok, err := ui.Confirm(fmt.Sprintf("Move %d files back?", len(rec.Moves)))
		if err != nil {
			return err
		}
		if !ok {
			ui.Warn("Aborted, nothing was changed.")
			return nil
		}
	}

	restored, left, errs := organizer.Undo(rec.Moves)
	for _, e := range errs {
		ui.Warn(e.Error())
	}
	ui.Success(fmt.Sprintf("Restored %d files", restored))

	rec.Moves = left
	return history.Update(path, rec)
}

func init() {

	f := rootCmd.Flags()
	f.StringVarP(&dir, "dir", "d", ".", "directory to organize (skips the folder picker)")
	f.StringVarP(&configPath, "config", "c", "", "path to a custom categories YAML file")
	f.BoolVar(&dryRun, "dry-run", false, "preview changes without moving files")
	// f.BoolVarP(&recursive, "recursive", "r", false, "include subdirectories (not implemented yet)")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	f.BoolVar(&allDrives, "all-drives", false, "also scan other drives / mounted disks when picking a folder")

	rootCmd.AddCommand(undoCmd)
	undoCmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
}

func main() {
	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true
	if err := rootCmd.Execute(); err != nil {
		if errors.Is(err, ui.ErrCancelled) {
			ui.Warn("Cancelled.")
			os.Exit(0)
		}
		ui.Error(err.Error())
		os.Exit(1)
	}
}
