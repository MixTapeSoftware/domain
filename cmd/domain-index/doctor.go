package main

import (
	"fmt"
	"net/url"
	"os"
	"runtime"
	"strings"
)

// ----------------------------------------------------------------- doctor

func runDoctor(cwd, configFile string) string {
	var out []string
	ok := func(s string) { out = append(out, "ok       "+s) }
	bad := func(s string) { out = append(out, "problem  "+s) }
	note := func(s string) { out = append(out, "         "+s) }
	done := func() string { return strings.Join(out, "\n") }
	out = append(out, "domain-index --doctor")
	ok(fmt.Sprintf("domain-index for %s/%s", runtime.GOOS, runtime.GOARCH))

	file, root := configFile, ""
	if file == "" {
		file, root = findConfig(cwd)
	}
	if file == "" {
		bad(fmt.Sprintf("no .domain/config.json found from %s up to the repository root, or in ~/.domain/projects for it", cwd))
		note("Run the domain skill's setup in this project; it writes the config.")
		return done()
	}
	cfg, err := loadConfig(file, root)
	if err != nil {
		bad(fmt.Sprintf("config %s can't be read: %s", file, err))
		return done()
	}
	ok("config " + file)
	for _, p := range cfg.Problems {
		bad(p)
	}
	token := ""
	if cfg.TokenEnv != "" {
		token = os.Getenv(cfg.TokenEnv)
	}
	switch {
	case cfg.TokenEnv == "":
		note("Fix tokenEnv first; the token isn't read until it names a Notion variable.")
	case token != "":
		ok(fmt.Sprintf("$%s is set (%d characters)", cfg.TokenEnv, len(token)))
	default:
		bad(fmt.Sprintf("$%s isn't set, so the hooks print nothing", cfg.TokenEnv))
		note("1. In Notion, open Settings → Connections → Develop or manage integrations, and create an internal integration.")
		note(`2. Give it the "Read content" capability only. Leave insert, update and comment capabilities off.`)
		note(fmt.Sprintf("3. Put the secret in your shell profile, never in a file the repo tracks: export %s=…", cfg.TokenEnv))
		note("4. On the dashboard page in Notion, open ••• → Connections and add the integration. Its child databases inherit access.")
	}
	host := cfg.APIBase
	if u, err := url.Parse(cfg.APIBase); err == nil {
		host = u.Hostname()
	}
	if proxy := proxyForBase(cfg.APIBase); proxy != nil {
		ok("HTTPS requests go through the proxy " + proxy.Host)
	} else if os.Getenv("HTTPS_PROXY") != "" || os.Getenv("https_proxy") != "" {
		ok(fmt.Sprintf("HTTPS_PROXY is set but not used for %s (NO_PROXY, or not an HTTPS address)", host))
	} else {
		ok("no HTTPS proxy configured")
	}
	ok(fmt.Sprintf("Notion API %s, version %s", cfg.APIBase, notionVersion))
	ok(fmt.Sprintf("budget %d tokens / %d characters; delta every %s min; timeout %s ms", cfg.Index.BudgetTokens, cfg.Index.MaxChars, formatNumber(cfg.Index.DeltaIntervalMinutes), formatNumber(cfg.Index.TimeoutMs)))

	if err := privateCacheDir(cfg); err != nil {
		bad(fmt.Sprintf("cache directory %s isn't writable: %s", cfg.CacheDir, errCode(err)))
	} else if probe, err := os.CreateTemp(cfg.CacheDir, ".doctor-*"); err != nil {
		bad(fmt.Sprintf("cache directory %s isn't writable: %s", cfg.CacheDir, errCode(err)))
	} else {
		probe.Close()
		_ = os.Remove(probe.Name())
		ok(fmt.Sprintf("cache directory %s is writable", cfg.CacheDir))
	}
	if m := openMirror(cfg, false); m != nil {
		ok(fmt.Sprintf("local mirror for search, term and governing: %d rows, synced %s", m.count, m.syncedAt))
		m.close()
	} else {
		ok("no local mirror yet; the next full, search, term or governing makes it")
	}

	if token != "" && len(cfg.Problems) == 0 {
		notion := newNotion(token, cfg, 10000)
		var me struct {
			Name string `json:"name"`
			ID   string `json:"id"`
		}
		if err := notion.get("/users/me", &me); err != nil {
			bad(err.Error())
			note("Fix the token first; the databases can't be checked without it.")
			return done()
		}
		if me.Name == "" {
			me.Name = me.ID
		}
		ok(fmt.Sprintf(`token belongs to the integration "%s"`, oneLine(me.Name)))
		schemas := map[string]*schema{}
		for _, db := range cfg.Databases {
			var ds dataSource
			if err := notion.get("/data_sources/"+cfg.DataSources[db], &ds); err != nil {
				bad(labels[db] + ": " + err.Error())
				continue
			}
			s := parseSchema(db, &ds)
			schemas[db] = s
			if len(s.Missing) > 0 {
				bad(fmt.Sprintf("%s is reachable but missing %s", labels[db], strings.Join(s.Missing, ", ")))
			} else {
				ok(fmt.Sprintf("%s is reachable (%d columns)", labels[db], len(s.Columns)))
			}
			if len(s.Outdated) > 0 {
				note(fmt.Sprintf("%s is from an older setup: %s. Running the domain skill's setup again brings it up to date.", labels[db], strings.Join(s.Outdated, "; ")))
			}
		}
		for _, db := range databases {
			if optional[db] && !contains(cfg.Databases, db) {
				ok(fmt.Sprintf("no %s database in the config; running the domain skill's setup again adds it", labels[db]))
			}
		}
		if schemas["decisions"] != nil {
			names := contextNames(schemas)
			for _, spec := range cfg.BoundedContexts {
				if _, found := findFold(names, spec.Name); !found {
					bad(fmt.Sprintf(`config bounded context "%s" isn't an option in Notion (%s)`, spec.Name, strings.Join(names, ", ")))
				}
			}
			if ctx := workOutContexts(cfg, cwd, names); len(ctx.Names) > 0 {
				ok(fmt.Sprintf("bounded contexts in use: %s (from %s)", strings.Join(ctx.Names, ", "), ctx.Reason))
			} else {
				ok("no bounded context worked out from changed paths or branch; full lists every title if they fit")
			}
		}
	}
	note("Codex: plugin hooks run only after you review and trust them in /hooks.")
	return done()
}
