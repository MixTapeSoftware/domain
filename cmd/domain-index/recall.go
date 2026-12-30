package main

// Recall test for the domain index.
//
// Each case in evals/recall/cases/*.json is a ticket, the branch and paths someone
// would work on for it, and the decision IDs that mattered. For each case this works
// out the bounded contexts the way the index does (paths from the project config,
// then the branch name) and checks how many of those decision IDs are in the tier-2
// titles the index would load. It also reports how big each bounded context's titles
// are against the index budget.
//
// A falling score, or one bounded context outgrowing the budget, is the signal to
// add an embedded (keyword + vector) index. See README.md.
//
//	domain-index recall [--config path/to/.domain/config.json] [--cases dir] [--json]
//
// Needs the same NOTION_TOKEN as the hooks. Unlike the hooks, it exits 1 on failure.

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type recallCase struct {
	Branch    string   `json:"branch"`
	Paths     []string `json:"paths"`
	Decisions []string `json:"decisions"`
}

type recallScore struct {
	Case     string   `json:"case"`
	Contexts []string `json:"contexts"`
	From     string   `json:"from"`
	Expected []string `json:"expected"`
	Found    []string `json:"found"`
	Missing  []string `json:"missing"`
}

func scoreCase(name string, c recallCase, cfg *config, names []string, rows rowSet) recallScore {
	canonical := func(found []string) []string {
		out := []string{}
		for _, n := range found {
			if k, ok := findFold(names, n); ok && !contains(out, k) {
				out = append(out, k)
			}
		}
		return out
	}
	score := recallScore{Case: name, From: "paths", Expected: c.Decisions, Found: []string{}, Missing: []string{}}
	if score.Expected == nil {
		score.Expected = []string{}
	}
	score.Contexts = canonical(contextsFromPaths(cfg.BoundedContexts, c.Paths))
	if len(score.Contexts) == 0 {
		score.Contexts, score.From = canonical(contextsFromBranch(cfg.BoundedContexts, names, c.Branch)), "branch"
	}
	if len(score.Contexts) == 0 {
		score.From = "none worked out: every title, if they fit the budget"
	}
	decisions, _ := workingSet(rows, score.Contexts, len(score.Contexts) == 0)
	loaded := map[string]*row{}
	for _, r := range decisions {
		loaded[r.UID] = r
	}
	for _, id := range score.Expected {
		if loaded[id] != nil {
			score.Found = append(score.Found, id)
			continue
		}
		where := "not found in Notion"
		for _, r := range rows["decisions"] {
			if r.UID != id {
				continue
			}
			where = strings.Join(r.Bcs, ", ")
			if where == "" {
				where = "no bounded context"
			}
			if r.Status != "" {
				where += ", " + r.Status
			}
		}
		score.Missing = append(score.Missing, fmt.Sprintf("%s [%s]", id, where))
	}
	return score
}

func recall(args arguments) error {
	cwd, _ := os.Getwd()
	file, root := args.config, ""
	if file == "" {
		file, root = findConfig(cwd)
	}
	if file == "" {
		return errors.New("No .domain/config.json found. Pass --config or run from the project.")
	}
	cfg, err := loadConfig(file, root)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if len(cfg.Problems) > 0 {
		return fmt.Errorf("%s: %s", file, strings.Join(cfg.Problems, "; "))
	}
	token := os.Getenv(cfg.TokenEnv)
	if token == "" {
		return fmt.Errorf("$%s isn't set.", cfg.TokenEnv)
	}
	dir := args.cases
	if dir == "" {
		dir = filepath.Join("evals", "recall", "cases")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("no cases (*.json) in %s; pass --cases", dir)
	}
	sort.Strings(files)

	notion := newNotion(token, cfg, 30000)
	dbs := []string{"decisions", "requirements"}
	schemas, err := loadSchemas(notion, cfg, dbs)
	if err != nil {
		return err
	}
	rows := rowSet{}
	for _, db := range dbs {
		if rows[db], err = queryRows(notion, schemas[db], nil); err != nil {
			return err
		}
	}
	names := contextNames(schemas)

	var results []recallScore
	expected, found := 0, 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var c recallCase
		if err := json.Unmarshal(data, &c); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		score := scoreCase(strings.TrimSuffix(filepath.Base(f), ".json"), c, cfg, names, rows)
		results = append(results, score)
		expected += len(score.Expected)
		found += len(score.Found)
	}

	type size struct {
		BoundedContext string `json:"boundedContext"`
		Decisions      int    `json:"decisions"`
		Requirements   int    `json:"requirements"`
		Tokens         int    `json:"tokens"`
	}
	var sizes []size
	for _, bc := range names {
		decisions, requirements := workingSet(rows, []string{bc}, false)
		var lines []string
		for _, r := range append(decisions, requirements...) {
			lines = append(lines, "- "+titleLine(r, false))
		}
		sizes = append(sizes, size{bc, len(decisions), len(requirements), estimateTokens(strings.Join(lines, "\n"))})
	}

	if args.asJSON {
		var score *float64
		if expected > 0 {
			v := float64(found) / float64(expected)
			score = &v
		}
		data, _ := json.MarshalIndent(map[string]any{"recall": score, "found": found, "expected": expected, "results": results, "sizes": sizes, "budgetTokens": cfg.Index.BudgetTokens}, "", "  ")
		fmt.Println(string(data))
		return nil
	}
	out := []string{"Recall: decisions that mattered, found in the tier-2 titles for the bounded contexts worked out", ""}
	width := 4
	for _, r := range results {
		width = max(width, len(r.Case))
	}
	for _, r := range results {
		where := r.From
		if len(r.Contexts) > 0 {
			where = fmt.Sprintf("%s (from %s)", strings.Join(r.Contexts, ", "), r.From)
		}
		out = append(out, fmt.Sprintf("%-*s  %2d/%d  %s", width, r.Case, len(r.Found), len(r.Expected), where))
		if len(r.Missing) > 0 {
			out = append(out, fmt.Sprintf("%-*s        missing %s", width, "", strings.Join(r.Missing, "; ")))
		}
	}
	overall := fmt.Sprintf("Overall: %d/%d", found, expected)
	if expected > 0 {
		overall += fmt.Sprintf(" = %d%%", int(math.Round(float64(found)/float64(expected)*100)))
	}
	out = append(out, "", overall, "", fmt.Sprintf("Tier-2 titles per bounded context (the whole index aims for %d tokens):", cfg.Index.BudgetTokens))
	for _, s := range sizes {
		flag := ""
		if float64(s.Tokens) > float64(cfg.Index.BudgetTokens)/3 {
			flag = "  <- more than a third of the budget"
		}
		out = append(out, fmt.Sprintf("  %s: %s, %s, about %d tokens%s", s.BoundedContext, plural(s.Decisions, "decision"), plural(s.Requirements, "requirement"), s.Tokens, flag))
	}
	out = append(out, fmt.Sprintf("  (%d Notion requests)", notion.requests.Load()))
	fmt.Println(strings.Join(out, "\n"))
	return nil
}

func runRecall(args arguments) int {
	if err := recall(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
