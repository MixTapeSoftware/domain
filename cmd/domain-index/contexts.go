package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ------------------------------------------------- bounded contexts in use

// Compiled once per glob: a session start matches every changed path against
// every bounded context's patterns.
var compiledGlobs sync.Map

func globToRegExp(glob string) *regexp.Regexp {
	if re, ok := compiledGlobs.Load(glob); ok {
		return re.(*regexp.Regexp)
	}
	re := compileGlob(glob)
	compiledGlobs.Store(glob, re)
	return re
}

func compileGlob(glob string) *regexp.Regexp {
	var re strings.Builder
	g := []rune(glob)
	for i := 0; i < len(g); i++ {
		switch c := g[i]; {
		case c == '*' && i+1 < len(g) && g[i+1] == '*':
			i++
			if i+1 < len(g) && g[i+1] == '/' {
				i++
				re.WriteString(`(?:.*/)?`)
			} else {
				re.WriteString(`.*`)
			}
		case c == '*':
			re.WriteString(`[^/]*`)
		case c == '?':
			re.WriteString(`[^/]`)
		default:
			re.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return regexp.MustCompile(`^(?s:` + re.String() + `)$`)
}

func matchesAny(globs []string, candidates ...string) (string, bool) {
	for _, g := range globs {
		re := globToRegExp(g)
		for _, c := range candidates {
			if re.MatchString(c) {
				return g, true
			}
		}
	}
	return "", false
}

// The bounded contexts whose path patterns match, the one with most paths first.
func contextsFromPaths(boundedContexts []contextSpec, paths []string) []string {
	type hit struct {
		name string
		n    int
	}
	var hits []hit
	for _, spec := range boundedContexts {
		n := 0
		for _, p := range paths {
			if _, ok := matchesAny(spec.Paths, p); ok {
				n++
			}
		}
		if n > 0 {
			hits = append(hits, hit{spec.Name, n})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].n > hits[j].n })
	names := []string{}
	for _, h := range hits {
		names = append(names, h.name)
	}
	return names
}

var slugGaps = regexp.MustCompile(`[\s_]+`)

func slug(s string) string {
	return slugGaps.ReplaceAllString(strings.TrimSpace(strings.ToLower(s)), "-")
}

func contextsFromBranch(boundedContexts []contextSpec, names []string, branch string) []string {
	found := []string{}
	if branch == "" {
		return found
	}
	b := strings.ToLower(branch)
	// A name or keyword matches only as whole words between separators, so "ship"
	// doesn't match a branch about relationships.
	asWords := func(word string) bool {
		return regexp.MustCompile(`(^|[/_.-])` + regexp.QuoteMeta(slug(word)) + `($|[/_.-])`).MatchString(b)
	}
	all := append([]string{}, names...)
	for _, spec := range boundedContexts {
		all = append(all, spec.Name)
	}
	seen := map[string]bool{}
	for _, name := range all {
		if seen[name] {
			continue
		}
		seen[name] = true
		matched := asWords(name)
		for _, spec := range boundedContexts {
			if spec.Name != name {
				continue
			}
			for _, keyword := range spec.Branch {
				matched = matched || asWords(keyword)
			}
		}
		if matched {
			found = append(found, name)
		}
	}
	return found
}

// gitRaw gives git's output as it is, and "" when git fails or takes too long.
func gitRaw(cwd string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func git(cwd string, args ...string) string { return strings.TrimSpace(gitRaw(cwd, args...)) }

// relativeTo gives target as a slash-separated path from root, and false when
// target is outside root.
func relativeTo(root, target string) (string, bool) {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "." {
		rel = ""
	}
	return rel, true
}

func changedPaths(root, cwd string) (paths []string, branch string) {
	top := git(cwd, "rev-parse", "--show-toplevel")
	if top == "" {
		return nil, ""
	}
	branch = git(cwd, "rev-parse", "--abbrev-ref", "HEAD")
	var files []string
	seen := map[string]bool{}
	add := func(f string) {
		if f != "" && !seen[f] {
			seen[f] = true
			files = append(files, f)
		}
	}
	// Not trimmed as a whole: the first line's status may start with a space.
	status := gitRaw(cwd, "status", "--porcelain", "--untracked-files=all")
	for _, line := range strings.Split(status, "\n") {
		if strings.TrimSpace(line) == "" || len(line) < 4 {
			continue
		}
		parts := strings.Split(line[3:], " -> ")
		add(strings.TrimSuffix(strings.TrimPrefix(parts[len(parts)-1], `"`), `"`))
	}
	base := git(cwd, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if base == "" {
		for _, b := range []string{"main", "master"} {
			if git(cwd, "rev-parse", "--verify", "--quiet", b) != "" {
				base = b
				break
			}
		}
	}
	if base != "" && branch != "" && branch != "HEAD" && base != branch && !strings.HasSuffix(base, "/"+branch) {
		if mergeBase := git(cwd, "merge-base", "HEAD", base); mergeBase != "" {
			diff := git(cwd, "diff", "--name-only", mergeBase+"...HEAD")
			lines := strings.Split(diff, "\n")
			if len(lines) > 5000 {
				lines = lines[:5000]
			}
			for _, f := range lines {
				add(f)
			}
		}
	}
	for _, f := range files {
		if rel, ok := relativeTo(root, filepath.Join(top, f)); ok && rel != "" {
			paths = append(paths, rel)
		}
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		if here, ok := relativeTo(root, abs); ok && here != "" {
			paths = append(paths, here+"/", here+"/.")
		}
	}
	if branch == "HEAD" {
		branch = ""
	}
	return paths, branch
}

type contextsInUse struct {
	Names  []string `json:"names"`
	Reason string   `json:"reason"`
}

func workOutContexts(cfg *config, cwd string, notionNames []string) contextsInUse {
	canonical := func(found []string) []string {
		names := []string{}
		for _, name := range found {
			if n, ok := findFold(notionNames, name); ok && !contains(names, n) {
				names = append(names, n)
			}
		}
		return names
	}
	paths, branch := changedPaths(cfg.Root, cwd)
	if names := canonical(contextsFromPaths(cfg.BoundedContexts, paths)); len(names) > 0 {
		return contextsInUse{names, "the paths changed on this branch"}
	}
	if names := canonical(contextsFromBranch(cfg.BoundedContexts, notionNames, branch)); len(names) > 0 {
		return contextsInUse{names, "the branch name " + branch}
	}
	return contextsInUse{Names: []string{}}
}
