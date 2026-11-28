package scanner

import (
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const maxDepth = 4

var logger *slog.Logger

func init() {
	logger = slog.New(slog.NewJSONHandler(io.Discard, nil))

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir := filepath.Join(cacheDir, "file-organizer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	logger = slog.New(slog.NewJSONHandler(f, nil))
}

func defaultRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		logger.Error("cannot find home folder", "error", err)
		return nil
	}

	candidates := []string{"Documents", "Downloads", "Desktop"}

	var roots []string
	for _, name := range candidates {
		p := filepath.Join(home, name)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			roots = append(roots, p)
		} else {
			logger.Warn("default folder missing", "path", p)
		}
	}
	return roots
}

func extraRoots() []string {
	home, _ := os.UserHomeDir()
	systemVol := strings.ToUpper(filepath.VolumeName(home))

	var roots []string

	if runtime.GOOS == "windows" {
		for c := 'A'; c <= 'Z'; c++ {
			vol := string(c) + ":"
			if vol == systemVol {
				continue
			}
			root := vol + `\`
			if _, err := os.Stat(root); err == nil {
				roots = append(roots, root)
			}
		}
		return roots
	}

	bases := []string{"/mnt", filepath.Join("/media", filepath.Base(home))}
	for _, base := range bases {
		entries, err := os.ReadDir(base)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				roots = append(roots, filepath.Join(base, e.Name()))
			}
		}
	}
	return roots
}

func Roots(includeOtherDrives bool) []string {
	roots := defaultRoots()
	if includeOtherDrives {
		roots = append(roots, extraRoots()...)
	}
	logger.Info("roots found", "count", len(roots), "roots", roots)
	return roots
}

func shouldSkip(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch strings.ToLower(name) {
	case "node_modules", "__pycache__", "venv", "env", "site-packages",
		"vendor", "target", "build", "dist", "bin", "obj", "out",
		"$recycle.bin", "system volume information", "windows",
		"appdata", "program files", "program files (x86)", "programdata":
		return true
	}
	return false
}

var projectMarkers = map[string]bool{
	".git":           true,
	"go.mod":         true,
	"package.json":   true,
	"pom.xml":        true,
	"build.gradle":   true,
	"pyproject.toml": true,
	"cargo.toml":     true,
	"cmakelists.txt": true,
}

func isProject(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := strings.ToLower(e.Name())
		if projectMarkers[name] {
			return true
		}
		if strings.HasSuffix(name, ".sln") || strings.HasSuffix(name, ".csproj") {
			return true
		}
	}
	return false
}

func depthOf(root, path string) int {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." {
		return 0
	}
	return strings.Count(rel, string(filepath.Separator)) + 1
}

func ScanFolders(roots []string) []string {
	var folders []string

	for _, root := range roots {
		logger.Info("scan started", "root", root)

		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				logger.Warn("cannot access", "path", path, "error", err)
				return nil
			}
			if !d.IsDir() {
				return nil
			}

			isRoot := path == root

			if !isRoot && shouldSkip(d.Name()) {
				return filepath.SkipDir
			}

			folders = append(folders, path)

			if !isRoot && isProject(path) {
				logger.Info("project detected, not entering", "path", path)
				return filepath.SkipDir
			}

			if maxDepth > 0 && depthOf(root, path) >= maxDepth {
				return filepath.SkipDir
			}

			return nil
		})

		logger.Info("scan finished", "root", root)
	}

	logger.Info("scan complete", "folders", len(folders))
	return folders
}
