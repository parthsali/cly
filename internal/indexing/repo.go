package indexing

import (
	"bufio"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/parthsali/cly/internal/embedding"
)

const (
	maxFileSizeBytes = 5 * 1024 * 1024 // skip files > 5MB
	binaryProbeBytes = 8000
)

// RepoIndexer handles indexing of repo files
type RepoIndexer struct {
	Embedder      *embedding.Client
	Index         Index
	ignorePatterns []string
	excludeDirs    map[string]struct{}
}

// NewRepoIndexer creates a new repo indexer and prepares default excludes
func NewRepoIndexer(embedder *embedding.Client, idx Index) *RepoIndexer {
	r := &RepoIndexer{
		Embedder: embedder,
		Index:    idx,
		excludeDirs: map[string]struct{}{
			".git":          {},
			"node_modules":  {},
			"vendor":        {},
			"dist":          {},
			"build":         {},
			"target":        {},
			".venv":         {},
			"venv":          {},
			"__pycache__":   {},
			".pytest_cache": {},
			".cache":        {},
			".next":         {},
			".nuxt":         {},
			".serverless":   {},
			".gradle":       {},
			".idea":         {},
			".vscode":       {},
			"public":        {},
			"out":           {},
			"bin":           {},
			"pkg":           {},
			".terraform":    {},
			".hg":           {},
			".bzr":          {},
		},
	}
	return r
}

// IndexFolder walks a folder, chunks files, embeds, and adds to index
// chunkSize = words per chunk
func (r *RepoIndexer) IndexFolder(root string, chunkSize int) error {
	// load .gitignore (heuristic)
	r.loadGitignore(root)

	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)

		// skip excluded directories entirely
		if d.IsDir() {
			// check simple excluded dir names
			if r.isExcludedDir(d.Name()) {
				return filepath.SkipDir
			}
			// check .gitignore-like patterns for directories
			if r.matchesIgnore(rel) {
				return filepath.SkipDir
			}
			return nil
		}

		// files only
		if !r.isCodeFile(path, root) {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		chunks := ChunkText(string(data), chunkSize)
		var docs []Document
		for i, chunk := range chunks {
			vec, err := r.Embedder.Embed(chunk)
			if err != nil {
				// return err to abort; optionally you may want to log and continue
				return err
			}
			docs = append(docs, Document{
				ID:     filepath.ToSlash(path) + "#" + strconv.Itoa(i),
				Text:   chunk,
				Vector: vec,
				Meta:   map[string]string{"file": filepath.ToSlash(path)},
			})
		}
		return r.Index.Add(docs)
	})
}

////////////////////////////////////////////////////////////////////////
// Ignore / include helpers
////////////////////////////////////////////////////////////////////////

func (r *RepoIndexer) isExcludedDir(name string) bool {
	_, ok := r.excludeDirs[name]
	return ok
}

func (r *RepoIndexer) loadGitignore(root string) {
	gitignorePath := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(gitignorePath)
	if err != nil {
		// missing .gitignore is fine
		return
	}

	lines := strings.Split(string(data), "\n")
	var patterns []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		patterns = append(patterns, l)
	}
	r.ignorePatterns = patterns
}

// matchesIgnore checks if a path (relative, slash-separated) matches any loaded ignore pattern.
// This is a heuristic implementation covering common cases (dir suffixes, globs, exact names).
func (r *RepoIndexer) matchesIgnore(rel string) bool {
	if len(r.ignorePatterns) == 0 {
		return false
	}
	rel = filepath.ToSlash(rel)
	for _, p := range r.ignorePatterns {
		p = strings.TrimSpace(p)
		if p == "" || strings.HasPrefix(p, "#") {
			continue
		}

		// directory pattern (ends with '/')
		if strings.HasSuffix(p, "/") {
			dir := strings.TrimSuffix(p, "/")
			dir = strings.TrimPrefix(dir, "./")
			dir = filepath.ToSlash(dir)
			if rel == dir || strings.HasPrefix(rel, dir+"/") {
				return true
			}
			continue
		}

		// absolute-like pattern (starting with '/'): match relative path directly
		if strings.HasPrefix(p, "/") {
			pp := strings.TrimPrefix(p, "/")
			pp = filepath.ToSlash(pp)
			if rel == pp || strings.HasPrefix(rel, pp+"/") {
				return true
			}
			// also try glob match
			if ok, _ := filepath.Match(pp, rel); ok {
				return true
			}
			continue
		}

		// contains wildcard or slash -> try filepath.Match against rel and base
		if strings.ContainsAny(p, "*?[") || strings.Contains(p, "/") {
			if ok, _ := filepath.Match(p, rel); ok {
				return true
			}
			if ok, _ := filepath.Match(p, filepath.Base(rel)); ok {
				return true
			}
			continue
		}

		// simple name: match either beginning path segment or exact
		if rel == p || strings.HasPrefix(rel, p+"/") || strings.Contains(rel, "/"+p+"/") || strings.HasSuffix(rel, "/"+p) {
			return true
		}
	}

	return false
}

////////////////////////////////////////////////////////////////////////
// Code-file detection
////////////////////////////////////////////////////////////////////////

var codeExtensions = map[string]struct{}{
	".go": {}, ".py": {}, ".js": {}, ".jsx": {}, ".ts": {}, ".tsx": {},
	".java": {}, ".kt": {}, ".kts": {}, ".scala": {}, ".c": {}, ".cpp": {},
	".cc": {}, ".cxx": {}, ".h": {}, ".hpp": {}, ".hh": {}, ".rs": {},
	".swift": {}, ".m": {}, ".mm": {}, ".cs": {}, ".php": {}, ".html": {},
	".htm": {}, ".css": {}, ".scss": {}, ".sass": {}, ".less": {}, ".xml": {},
	".json": {}, ".yml": {}, ".yaml": {}, ".toml": {}, ".ini": {}, ".env": {},
	".sh": {}, ".bash": {}, ".zsh": {}, ".ps1": {}, ".pl": {}, ".rb": {},
	".erl": {}, ".ex": {}, ".exs": {}, ".lua": {}, ".r": {}, ".jl": {},
	".sql": {}, ".ipynb": {}, ".dart": {}, ".gradle": {}, ".groovy": {},
}

var codeFilenames = map[string]struct{}{
	"Makefile": {}, "Dockerfile": {}, "BUILD": {}, "WORKSPACE": {},
	"package.json": {}, "pyproject.toml": {}, "requirements.txt": {},
	"go.mod": {}, "go.sum": {}, "Pipfile": {}, "composer.json": {},
	"package-lock.json": {}, "yarn.lock": {}, "pnpm-lock.yaml": {},
	"Cargo.toml": {}, "Cargo.lock": {}, "Gemfile": {}, "Gemfile.lock": {},
}

func (r *RepoIndexer) isCodeFile(fullpath, root string) bool {
	// normalize relative path
	rel, err := filepath.Rel(root, fullpath)
	if err != nil {
		rel = filepath.Base(fullpath)
	}
	rel = filepath.ToSlash(rel)

	// quick excluded-dir check by path segments
	segments := strings.Split(rel, "/")
	for _, seg := range segments {
		if seg == "" {
			continue
		}
		if r.isExcludedDir(seg) {
			return false
		}
	}

	// honor .gitignore heuristics
	if r.matchesIgnore(rel) {
		return false
	}

	// check file size
	info, err := os.Stat(fullpath)
	if err != nil {
		return false
	}
	if info.Size() > maxFileSizeBytes {
		return false
	}

	name := filepath.Base(fullpath)
	ext := strings.ToLower(filepath.Ext(name))

	// match known filenames with no extension
	if _, ok := codeFilenames[name]; ok {
		return true
	}

	// match by extension
	if _, ok := codeExtensions[ext]; ok {
		// skip images/binaries even if they have an extension we might have included accidentally
		// (we do a binary probe below too)
		return !isBinaryFile(fullpath)
	}

	// if no extension, check shebang (scripts)
	if ext == "" {
		if hasShebang(fullpath) {
			return true
		}
	}

	// fallback: check if text-like and small (this may include config files)
	if !isBinaryFile(fullpath) {
		// treat small text files as code/config by default
		return true
	}

	return false
}

func hasShebang(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	r := bufio.NewReader(f)
	line, err := r.ReadString('\n')
	if err != nil && err != io.EOF {
		return false
	}
	return strings.HasPrefix(line, "#!")
}

// isBinaryFile heuristically tests first N bytes for nulls or non-text bytes.
func isBinaryFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		// if we cannot open, safer to treat as non-code
		return true
	}
	defer f.Close()

	buf := make([]byte, binaryProbeBytes)
	n, _ := f.Read(buf)
	if n == 0 {
		return false
	}
	buf = buf[:n]

	// if any null byte -> binary
	for _, b := range buf {
		if b == 0 {
			return true
		}
	}

	// count non-printable except common whitespace
	nonPrintable := 0
	for _, b := range buf {
		if (b < 32 || b > 126) && b != '\n' && b != '\r' && b != '\t' {
			nonPrintable++
		}
	}

	// if more than 30% of the probed bytes are non-printable -> binary
	if float64(nonPrintable)/float64(len(buf)) > 0.30 {
		return true
	}
	return false
}

