// domain-index gives an agent session an index of the team's Notion Glossary,
// Decisions, Open questions and Requirements. Search and term read Findings too.
//
//	domain-index full                  tiers 1 and 2 (SessionStart hook)
//	domain-index context <name> [...]  tier 2 for the bounded contexts named
//	domain-index delta                 lines changed since this session's last index
//	                                   (UserPromptSubmit hook)
//	domain-index --doctor              explains the setup and what is missing
//
// Three more commands answer from a local mirror of the databases (a SQLite
// file in the cache directory, see store.go):
//
//	domain-index search [<text>]        rows matching the text, best first
//	domain-index term <name>            a glossary row with the rows it links to
//	domain-index governing <path> [...] decisions and requirements for a file
//
// Flags: --stats      sizes and timings, on stderr
//
//	--session ID session to read and write (hooks pass it on stdin)
//	--config F   project config (default: nearest .domain/config.json, else the
//	             project's in ~/.domain/projects)
//	--force      delta: ask Notion even if the interval hasn't passed
//	--type T, --status S, --context C, --limit N   search: narrow the rows
//
// The index points to pages; it never replaces them. Every failure exits 0 so a
// session always starts. `recall` is the one exception: it is a test, run by hand.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type arguments struct {
	mode                         string
	names                        []string
	stats, doctor, force, asJSON bool
	session, config              string
	kind, status, context, limit string
	cases                        string
}

func parseArgs(argv []string) arguments {
	var args arguments
	next := func(i *int) string {
		*i++
		if *i < len(argv) {
			return argv[*i]
		}
		return ""
	}
	for i := 0; i < len(argv); i++ {
		switch a := argv[i]; a {
		case "--stats":
			args.stats = true
		case "--doctor":
			args.doctor = true
		case "--force":
			args.force = true
		case "--json":
			args.asJSON = true
		case "--session":
			args.session = next(&i)
		case "--config":
			if file := next(&i); file != "" {
				args.config, _ = filepath.Abs(file)
			}
		case "--cases":
			args.cases = next(&i)
		case "--type":
			args.kind = next(&i)
		case "--status":
			args.status = next(&i)
		case "--context":
			args.context = next(&i)
		case "--limit":
			args.limit = next(&i)
		default:
			if args.mode == "" {
				args.mode = a
			} else {
				args.names = append(args.names, a)
			}
		}
	}
	return args
}

type hookInput struct {
	Cwd       string `json:"cwd"`
	SessionID string `json:"session_id"`
}

// A hook gets its session and folder as JSON on stdin. Whatever has arrived
// after 300 ms is used, so a stdin left open never holds up a session.
func readHookInput() hookInput {
	var hook hookInput
	if info, err := os.Stdin.Stat(); err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return hook
	}
	var mu sync.Mutex
	var data []byte
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 64*1024)
		for {
			n, err := os.Stdin.Read(buf)
			mu.Lock()
			data = append(data, buf[:n]...)
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
	}
	mu.Lock()
	text := strings.TrimSpace(string(data))
	mu.Unlock()
	if strings.HasPrefix(text, "{") {
		_ = json.Unmarshal([]byte(text), &hook)
	}
	return hook
}

// selfCommand is what an agent runs to call this program again. The plugin's
// launcher passes its own path, since it is the launcher that finds the binary.
func selfCommand() string {
	if launcher := os.Getenv("DOMAIN_INDEX_LAUNCHER"); launcher != "" {
		return `sh "` + launcher + `"`
	}
	self, err := os.Executable()
	if err != nil {
		self = os.Args[0]
	}
	return `"` + self + `"`
}

func stats(mode string, r *result, cfg *config) string {
	lines := []string{fmt.Sprintf("domain-index %s: %d characters, about %d tokens (budget %d tokens, %d characters; tokens estimated as characters ÷ %s)",
		mode, jsLen(r.text), estimateTokens(r.text), cfg.Index.BudgetTokens, cfg.Index.MaxChars, formatNumber(charsPerToken))}
	if len(r.sizes) > 0 {
		var sizes []string
		for _, s := range r.sizes {
			sizes = append(sizes, fmt.Sprintf("%s %d", s.name, s.size))
		}
		lines = append(lines, "  sections: "+strings.Join(sizes, " · ")+" characters")
	}
	if r.level != nil {
		line := "  shortened: no"
		if r.shortened {
			def := "full"
			if r.level.Def >= 0 {
				def = fmt.Sprint(r.level.Def)
			}
			line = fmt.Sprintf("  shortened: yes (definitions %s, titles %s)", def, r.level.Titles)
		}
		if r.over > 0 {
			line += fmt.Sprintf(", still %d tokens over", r.over)
		}
		lines = append(lines, line)
	}
	if r.ctx != nil {
		line := "  bounded contexts in use: none worked out"
		if len(r.ctx.Names) > 0 {
			line = "  bounded contexts in use: " + strings.Join(r.ctx.Names, ", ")
		}
		if r.ctx.Reason != "" {
			line += " (from " + r.ctx.Reason + ")"
		}
		lines = append(lines, line)
	}
	if r.notion != nil {
		lines = append(lines, fmt.Sprintf("  Notion: %d requests in %d ms", r.notion.requests.Load(), time.Since(r.notion.started).Milliseconds()))
	} else {
		lines = append(lines, "  Notion: no requests")
	}
	return strings.Join(lines, "\n") + "\n"
}

// Only one of the answer and the watchdog's line is ever printed.
var output sync.Mutex

// Stops the watchdog once Notion has answered, in every mode that asks it. The
// requests have their own deadline, and what is left is local work, which mustn't
// throw a finished answer away.
var notionAnswered = func() {}

func write(text string) {
	if text == "" {
		return
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	_, _ = os.Stdout.WriteString(text)
}

var queryModes = []string{"search", "term", "governing"}

func runCommand() {
	args := parseArgs(os.Args[1:])
	if args.mode == "recall" {
		os.Exit(runRecall(args))
	}
	hook := readHookInput()
	cwd := hook.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	if args.doctor {
		write(runDoctor(cwd, args.config))
		return
	}
	mode := args.mode
	if mode == "" {
		mode = "full"
	}
	// A hook stays silent when the project isn't set up; a command an agent ran always answers.
	query := contains(queryModes, mode)
	asked := query || mode == "context"
	if !asked && mode != "full" && mode != "delta" {
		fmt.Fprintf(os.Stderr, "Unknown mode \"%s\". Use full, context <bounded context…>, delta, search, term, governing or --doctor.\n", mode)
		return
	}
	file, root := args.config, ""
	if file == "" {
		file, root = findConfig(cwd)
	}
	if file == "" {
		if asked {
			write("No .domain/config.json here, or in ~/.domain/projects for this project; run the domain skill's setup first.")
		}
		return // not set up in this project: print nothing
	}
	cfg, err := loadConfig(file, root)
	if err != nil {
		write(unavailableLine(fmt.Sprintf("%s can't be read (%s)", file, err)))
		return
	}
	if cfg.TokenEnv == "" {
		write(unavailableLine(fmt.Sprintf("%s is incomplete (%s)", file, cfg.Problems[0])))
		return
	}
	token := os.Getenv(cfg.TokenEnv)
	// search, term and governing can still answer from a mirror made earlier.
	if token == "" && !query {
		if mode == "context" {
			write(fmt.Sprintf("$%s isn't set. Run --doctor for the setup, or query Notion through the MCP.", cfg.TokenEnv))
		}
		return // no token: print nothing
	}
	if len(cfg.Problems) > 0 {
		write(unavailableLine(fmt.Sprintf("%s is incomplete (%s)", file, cfg.Problems[0])))
		return
	}
	session := args.session
	if session == "" {
		session = hook.SessionID
	}

	// Hard stop: whatever happens, give the session back within the timeout.
	grace := 250.0
	if asked {
		grace = 8000
	}
	watchdog := time.AfterFunc(time.Duration((cfg.Index.TimeoutMs+grace)*float64(time.Millisecond)), func() {
		output.Lock()
		write(unavailableLine(fmt.Sprintf("Notion didn't answer within %s s", formatNumber(cfg.Index.TimeoutMs/1000))))
		os.Exit(0)
	})
	notionAnswered = func() { watchdog.Stop() }

	var r *result
	switch {
	case mode == "full":
		r, err = runFull(cfg, token, cwd, session)
	case mode == "context":
		r, err = runContext(cfg, token, args.names)
	case query:
		r, err = runQuery(mode, cfg, token, cwd, args)
	case session != "":
		r, err = runDelta(cfg, token, session, args.force)
	default:
		r = &result{}
	}
	output.Lock()
	if err != nil {
		if mode == "delta" {
			return // a failing delta stays quiet; the next full reports it
		}
		why := err.Error()
		if !isUnavailable(err) {
			why = fmt.Sprintf("an unexpected error (%s)", why)
		}
		write(unavailableLine(why))
		return
	}
	write(r.text)
	if args.stats {
		fmt.Fprint(os.Stderr, stats(mode, r, cfg))
	}
}

func main() {
	// Nothing here may stop a session from starting, so every way out is exit 0.
	defer func() {
		_ = recover()
		os.Exit(0)
	}()
	runCommand()
}
