package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
)

const notionVersion = "2026-03-11"

const (
	spans     = "Spans contexts"
	outside   = "Outside the system"
	noContext = "No bounded context"
	// Conservative for text full of IDs.
	charsPerToken = 3.5
)

var (
	// Every database the program knows, in the order they're listed. Findings came
	// later, so a config may leave it out; the other four are required.
	databases = []string{"glossary", "decisions", "openQuestions", "requirements", "findings"}
	optional  = map[string]bool{"findings": true}
	labels    = map[string]string{
		"glossary":      "Glossary",
		"decisions":     "Decisions",
		"openQuestions": "Open questions",
		"requirements":  "Requirements",
		"findings":      "Findings",
	}
	retired = map[string]bool{"Superseded": true, "Deprecated": true, "Dropped": true, "Overturned": true}
	// The columns the index reads by name, in the order they are asked for.
	columnKeys  = []string{"bc", "status", "built", "kind", "def", "replaces", "about", "avoid", "refers", "summary", "evidence", "source", "checked", "terms"}
	columnNames = map[string]string{
		"bc":       "Bounded context",
		"status":   "Status",
		"built":    "Built",
		"kind":     "Kind",
		"def":      "Definition",
		"replaces": "Replaces",
		"about":    "About",
		"avoid":    "Avoid",
		// Read for the local mirror only; the index doesn't print them.
		"refers":   "Refers to",
		"summary":  "Summary",
		"evidence": "Evidence",
		"source":   "Source",
		"checked":  "Checked on",
		"terms":    "Glossary terms",
	}
	// Columns read from one database only, because other databases have a column of
	// the same name that the program doesn't need (Source and Glossary terms).
	columnOnlyIn = map[string]string{"evidence": "findings", "source": "findings", "checked": "findings", "terms": "findings"}
	propKeys     = append([]string{"title", "uid"}, columnKeys...)
	required     = map[string][]string{
		"glossary":      {"title", "bc", "status", "def", "kind", "replaces"},
		"decisions":     {"title", "uid", "bc", "status", "built"},
		"openQuestions": {"title", "uid", "bc", "status"},
		"requirements":  {"title", "uid", "bc", "status", "built"},
		"findings":      {"title", "uid", "bc", "status", "checked"},
	}
	// Columns a Glossary from an older setup may not have yet. The index works
	// without them; --doctor says that running setup again adds them.
	laterGlossaryColumns = []string{"Refers to", "About", "Avoid"}
)

type indexSettings struct {
	BudgetTokens int `json:"budgetTokens"`
	// Claude Code passes at most 10,000 characters of hook output to the model
	// and saves anything longer to a file, showing only a 2,000-character preview.
	MaxChars             int     `json:"maxChars"`
	DeltaIntervalMinutes float64 `json:"deltaIntervalMinutes"`
	TimeoutMs            float64 `json:"timeoutMs"`
}

var defaults = indexSettings{BudgetTokens: 3000, MaxChars: 9500, DeltaIntervalMinutes: 5, TimeoutMs: 3000}

type contextSpec struct {
	Name   string
	Paths  []string `json:"paths"`
	Branch []string `json:"branch"`
}

type config struct {
	File, Root, CacheDir string
	Product              string
	TokenEnv             string // empty when the config names a variable that isn't allowed
	APIBase              string
	ContextMap           string
	DataModels           string
	Dashboard            string
	DataSources          map[string]string
	Databases            []string // the databases this config names, in the order of `databases`
	Index                indexSettings
	BoundedContexts      []contextSpec
	Problems             []string
}

// ----------------------------------------------------------------- helpers

// jsLen counts UTF-16 code units, which is how Claude Code measures hook output.
func jsLen(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n++
		}
		n++
	}
	return n
}

// compareText orders text for display: by letters first, then by case.
func compareText(a, b string) int {
	if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func sameFold(a, b string) bool { return strings.ToLower(a) == strings.ToLower(b) }

func findFold(list []string, name string) (string, bool) {
	for _, n := range list {
		if sameFold(n, name) {
			return n, true
		}
	}
	return "", false
}

func jsonString(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

var errnoNames = map[syscall.Errno]string{
	syscall.ECONNREFUSED: "ECONNREFUSED",
	syscall.ECONNRESET:   "ECONNRESET",
	syscall.ETIMEDOUT:    "ETIMEDOUT",
	syscall.EHOSTUNREACH: "EHOSTUNREACH",
	syscall.ENETUNREACH:  "ENETUNREACH",
	syscall.EPIPE:        "EPIPE",
	syscall.ENOTDIR:      "ENOTDIR",
	syscall.EEXIST:       "EEXIST",
	syscall.EACCES:       "EACCES",
	syscall.EPERM:        "EPERM",
	syscall.ENOENT:       "ENOENT",
	syscall.EROFS:        "EROFS",
	syscall.ENOSPC:       "ENOSPC",
}

// errCode gives a short reason for a failed request or file operation: the
// system's name for it when there is one, and otherwise the innermost message,
// which never carries the request's URL or headers.
func errCode(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		if name, ok := errnoNames[errno]; ok {
			return name
		}
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return "ENOTFOUND"
	}
	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		return "ECONNRESET"
	}
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return err.Error()
		}
		err = inner
	}
}

// An object's keys in the order the file gives them. The order of bounded
// contexts in the config, and of columns in a Notion database, is shown as is.
type orderedObject struct {
	keys   []string
	values map[string]json.RawMessage
}

func (o *orderedObject) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if tok == nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return errors.New("expected an object")
	}
	o.values = map[string]json.RawMessage{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		key, _ := tok.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		if _, seen := o.values[key]; !seen {
			o.keys = append(o.keys, key)
		}
		o.values[key] = raw
	}
	return nil
}

// ------------------------------------------------------------------ config

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// findConfig gives the project's config and the root of the checkout it's for: the
// nearest .domain/config.json up to the repository root, or else the one setup
// keeps in the user's home folder for a team that doesn't want it in the repository.
func findConfig(startDir string) (file, root string) {
	if env := os.Getenv("DOMAIN_CONFIG"); env != "" {
		abs, _ := filepath.Abs(env)
		return abs, ""
	}
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", ""
	}
	for {
		candidate := filepath.Join(dir, ".domain", "config.json")
		if exists(candidate) {
			return candidate, dir
		}
		if exists(filepath.Join(dir, ".git")) {
			// A git worktree uses its main checkout's.
			for _, checkout := range []string{dir, mainCheckout(dir)} {
				if candidate := homeConfig(checkout); candidate != "" && exists(candidate) {
					return candidate, dir
				}
			}
			return "", ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ""
		}
		dir = parent
	}
}

func homeProjectsDir() string {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return ""
	}
	return filepath.Join(home, ".domain", "projects")
}

// The config in the home folder sits under the checkout's real path:
// ~/.domain/projects/home/sam/src/shop/config.json for /home/sam/src/shop.
func homeConfig(checkout string) string {
	projects := homeProjectsDir()
	if checkout == "" || projects == "" {
		return ""
	}
	if real, err := filepath.EvalSymlinks(checkout); err == nil {
		checkout = real
	}
	return filepath.Join(projects, checkout, "config.json")
}

// mainCheckout gives the main checkout of a git worktree, whose .git is a file
// naming its folder under the main checkout's .git/worktrees, or "".
func mainCheckout(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ".git"))
	if err != nil {
		return ""
	}
	gitdir, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
	if !ok {
		return ""
	}
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(dir, gitdir)
	}
	gitdir = filepath.Clean(gitdir)
	sep := string(filepath.Separator)
	if i := strings.LastIndex(gitdir, sep+".git"+sep+"worktrees"+sep); i > 0 {
		return gitdir[:i]
	}
	return ""
}

// projectRoot gives the checkout a config named directly (--config or
// DOMAIN_CONFIG) is for.
func projectRoot(file string) string {
	dir := filepath.Dir(file)
	if filepath.Base(dir) == ".domain" {
		return filepath.Dir(dir)
	}
	if projects := homeProjectsDir(); projects != "" {
		if rel, ok := relativeTo(projects, dir); ok && rel != "" {
			return string(filepath.Separator) + filepath.FromSlash(rel)
		}
	}
	return dir
}

// The cache holds only what each session can rebuild from Notion, so it lives in the
// user's cache directory, outside every project, where nothing can commit or ship it.
func userCacheDir() string {
	if env := os.Getenv("DOMAIN_CACHE_DIR"); env != "" {
		abs, _ := filepath.Abs(env)
		return abs
	}
	// Without $HOME, the folder the launcher uses ("$HOME/.cache" is then /.cache),
	// never one relative to the working directory, which is usually the project.
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		home = string(filepath.Separator)
	}
	base := filepath.Join(home, ".cache")
	if runtime.GOOS == "darwin" {
		base = filepath.Join(home, "Library", "Caches")
	} else if xdg := os.Getenv("XDG_CACHE_HOME"); filepath.IsAbs(xdg) {
		base = xdg
	}
	return filepath.Join(base, "domain-index")
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_-]`)

func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

// One folder per project checkout: a readable name plus a hash of its real path.
func projectCacheDir(root string) string {
	realPath := root
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		realPath = resolved
	}
	name := firstRunes(unsafeName.ReplaceAllString(filepath.Base(realPath), "-"), 40)
	if name == "" {
		name = "project"
	}
	sum := sha256.Sum256([]byte(realPath))
	return filepath.Join(userCacheDir(), name+"-"+hex.EncodeToString(sum[:])[:12])
}

var (
	notionID    = regexp.MustCompile(`^[0-9a-f]{32}$`)
	envVarName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	hasNotion   = regexp.MustCompile(`(?i)notion`)
	trailingSep = regexp.MustCompile(`/+$`)
)

func normalizeID(value string) string {
	hexID := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(strings.TrimPrefix(value, "collection://"), "-", "")))
	if notionID.MatchString(hexID) {
		return hexID
	}
	return ""
}

// The committed config chooses which environment variable is sent to Notion as the
// bearer token, so it may only name a Notion variable: an edited config can't point
// it at another secret.
func validTokenEnv(name string) bool {
	return envVarName.MatchString(name) && hasNotion.MatchString(name)
}

// loadConfig reads the config for the checkout at root, or for the one its place
// names when root is "".
func loadConfig(file, root string) (*config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, errors.New(errCode(err))
	}
	var raw struct {
		Product  string          `json:"product"`
		TokenEnv json.RawMessage `json:"tokenEnv"`
		Notion   struct {
			Dashboard  struct{ URL string } `json:"dashboard"`
			ContextMap struct{ URL string } `json:"contextMap"`
			DataModels struct{ URL string } `json:"dataModels"`
			Databases  map[string]struct {
				DataSourceID any `json:"dataSourceId"`
			} `json:"databases"`
		} `json:"notion"`
		Index           json.RawMessage `json:"index"`
		BoundedContexts orderedObject   `json:"boundedContexts"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if root == "" {
		root = projectRoot(file)
	}
	apiBase := os.Getenv("DOMAIN_NOTION_API_BASE")
	if apiBase == "" {
		apiBase = "https://api.notion.com/v1"
	}
	cfg := &config{
		File:        file,
		Root:        root,
		CacheDir:    projectCacheDir(root),
		Product:     raw.Product,
		TokenEnv:    "NOTION_TOKEN",
		APIBase:     trailingSep.ReplaceAllString(apiBase, ""),
		ContextMap:  raw.Notion.ContextMap.URL,
		DataModels:  raw.Notion.DataModels.URL,
		Dashboard:   raw.Notion.Dashboard.URL,
		DataSources: map[string]string{},
		Index:       defaults,
	}
	if cfg.Product == "" {
		cfg.Product = "this product"
	}
	if len(raw.Index) > 0 && string(raw.Index) != "null" {
		if err := json.Unmarshal(raw.Index, &cfg.Index); err != nil {
			return nil, fmt.Errorf("index: %w", err)
		}
	}
	if len(raw.TokenEnv) > 0 && string(raw.TokenEnv) != "null" {
		var name string
		if json.Unmarshal(raw.TokenEnv, &name) != nil || !validTokenEnv(name) {
			cfg.Problems = append(cfg.Problems, fmt.Sprintf("tokenEnv must name an environment variable with NOTION in it, such as NOTION_TOKEN (got %s)", raw.TokenEnv))
			name = ""
		}
		cfg.TokenEnv = name
	}
	for _, db := range databases {
		entry, named := raw.Notion.Databases[db]
		if optional[db] && !named {
			continue
		}
		id := ""
		if s, ok := entry.DataSourceID.(string); ok {
			id = normalizeID(s)
		}
		if id == "" {
			cfg.Problems = append(cfg.Problems, fmt.Sprintf("notion.databases.%s.dataSourceId is missing or not a Notion ID", db))
		}
		cfg.DataSources[db] = id
		cfg.Databases = append(cfg.Databases, db)
	}
	for _, name := range raw.BoundedContexts.keys {
		spec := contextSpec{}
		// A bounded context with nothing usable under it still counts as named.
		_ = json.Unmarshal(raw.BoundedContexts.values[name], &spec)
		spec.Name = name
		cfg.BoundedContexts = append(cfg.BoundedContexts, spec)
	}
	return cfg, nil
}

func (c *config) contextSpec(name string) *contextSpec {
	for i := range c.BoundedContexts {
		if c.BoundedContexts[i].Name == name {
			return &c.BoundedContexts[i]
		}
	}
	return nil
}
