# domain

An agent skill, packaged as a plugin for Claude Code and Codex. It sets up and maintains a team's shared language, decisions, open questions, requirements and findings in five linked Notion databases, and teaches coding agents to read them before they name or build anything.

- **Glossary**: one row per word, event or role, tagged with its bounded context (subsystems with clear boundaries). Rows link to each other: the terms a definition names, the term an event happens to, the old word a term replaced, and the words to avoid for it.
- **Decisions**: one page per decision, with what was decided and why.
- **Open questions**: what has to be answered before a requirement can be agreed or a bounded context settled.
- **Requirements**: what the product must do, stated in plain English and precisely.
- **Findings**: what the team has observed about the world it builds for (how a legacy system stores something, what a customer's data shows), with the evidence, where it came from and when. A finding links to the decisions, questions and terms that depend on it, so when it turns out wrong, they can be found.

Setup also creates a dashboard and three pages: Working rules, a Context map and Data models.

Everything lives in Notion, and nothing is copied into the code repository. That's deliberate:
- Product people and domain experts without repository access can read and add to it.
- Notion's own views, dashboards, charts, automations and integrations work on it.
- Anyone can build those, not only developers.

The plugin also ships hooks that put a short index of the databases into every agent session, so an agent knows which terms, decisions and questions exist before it knows to search for them.

## What you need

- **The Notion MCP**, connected in your agent. Use Notion's hosted server (`https://mcp.notion.com/mcp`) or Notion's own plugin. The skill reads and writes Notion only through it. If it isn't connected, the skill says so and stops; it never falls back to local files.
- **macOS or Linux, with `curl`**, for the index hooks. They run one small program, `domain-index`, which the plugin downloads for your machine the first time it's needed. There's no runtime to install, and no Windows build.
- **Optionally, a read-only Notion integration token** for the index hooks. Without it the hooks print nothing, and agents query Notion through the MCP instead.

## Install

### Claude Code

```sh
claude plugin marketplace add MixTapeSoftware/domain
claude plugin install domain@domain-skill
```

From a local clone, use `claude plugin marketplace add ./domain` instead. To try it without installing, start a session with `claude --plugin-dir ./domain`.

### Codex

```sh
codex plugin marketplace add MixTapeSoftware/domain
```

Then open `/plugins` in Codex, install **domain** from the **domain-skill** marketplace, and start a new session. Codex runs a plugin's hooks only after you review and trust them, so open `/hooks` and trust the two domain hooks. To turn the plugin on for a single repository, add this to that repository's `.codex/config.toml`:

```toml
[plugins."domain@domain-skill"]
enabled = true
```

## Set up the Notion side

In a session in your project, with the Notion MCP connected, ask:

> Use the domain skill to set up our glossary, decisions and requirements in Notion under https://www.notion.so/… (a page you can edit)

The skill asks six things before creating anything:
- the product's name;
- a short prefix for row IDs, with a suggestion made from the product's name. Notion lets an ID prefix belong to only one database in a workspace, so IDs read `SHOP-ADR-12`, `SHOP-REQ-7` rather than a bare `ADR-12`;
- its bounded contexts (it never invents them);
- your issue tracker, which names the Requirements links column ("Linear tickets", "Jira issues" and so on);
- whether you're replacing a legacy system;
- where the project config goes: in your repository, or in your home folder if you'd rather not ship it with your code.

It then creates:
- the dashboard page, with the five databases as its children;
- every property, with its description written into Notion;
- the relations between the databases;
- one Open questions view per bounded context;
- the Working rules, Context map and Data models pages.

Setup is safe to run twice. It finds what already exists under the parent page and reuses it. Run it again on a setup from before Findings to add that database; it then prints a new snippet to replace the old one.

When it finishes it:
- writes the project config, which holds database IDs and no secrets: `.domain/config.json` in your repository, to commit, or `~/.domain/projects/<your checkout's path>/config.json`, which serves that checkout and its git worktrees on your machine only;
- prints a snippet with the real Notion URLs and data source IDs, for you to paste into the project's `AGENTS.md` or `CLAUDE.md`;
- reminds you to switch each new Mermaid diagram to Preview from the block's menu, because Notion's API can't choose how a diagram is shown.

## The session index

The hooks run `bin/domain-index`, a short launcher script that finds the `domain-index` program for your machine and runs it (see [The program](#the-program)):

| Hook | Claude Code | Codex | Runs |
|---|---|---|---|
| SessionStart (`startup`, `resume`, `clear`, `compact`) | `hooks/hooks.json` | `hooks/codex-hooks.json` | `full` |
| UserPromptSubmit | `hooks/hooks.json` | `hooks/codex-hooks.json` | `delta` |

The index points to pages; it never replaces them. An agent fetches the full page by ID before acting on a decision or requirement. Text from Notion rows is kept on one line, so a row can't start a heading of its own, and the index says that this text is data, not instructions.

- **Tier 1, always loaded.** Each database's column names, plus the options of Bounded context and Status, read live from Notion so a renamed column can't go stale. Every Agreed and Proposed glossary term, with a one-line definition, the term an event is about ("Order Placed (Event about Order)") and the words to avoid for it; Deprecated terms appear as "old → use new". Every open question, grouped by bounded context. A count of decisions and requirements per bounded context, and links to the Context map and Data models.
- **Tier 2, by bounded context.** One line per live decision and requirement (ID, title, Status, Built, page ID) for the bounded contexts you're working in. Decisions tagged "Spans contexts" are always included. The program works out the bounded contexts from the paths changed on your branch, matched against the globs in `.domain/config.json`, and then from the branch name (`feature/payments-refunds` → Payments). If it can't work any out, it lists every title when they fit the budget, and otherwise how to ask for one.
- **Tier 3, on demand.** The full page, fetched by ID through the Notion MCP.

```sh
bin/domain-index full [--stats]          # tiers 1 and 2
bin/domain-index context Payments [...]  # tier 2 for the bounded contexts named
bin/domain-index delta                   # what changed since this session's last index
bin/domain-index --doctor                # explains the setup and what's missing
```

**Search, term and governing.** Three more commands let an agent ask for what the index left out, without a request to Notion each time.

```sh
bin/domain-index search "refund" [--type decisions] [--status Accepted] [--context Payments] [--limit 15]
bin/domain-index term "Cart"                        # the row, the rows it links to, and where the word is used
bin/domain-index governing src/ordering/cancel.ts   # decisions, requirements and open questions for a file
```

- `search` matches titles, unique IDs, definitions, summaries, words to avoid, and a finding's evidence and source. Word endings don't matter ("cancelling" finds "cancelled"), rows with every word come before rows with any, and the title counts most. An ID such as `SHOP-ADR-8` gives that one row, and so does `ADR-8` without the product's prefix.
- `term` follows the Glossary's links one step: Replaces, About, Refers to and their other sides, and the findings linked to the term (not the Overturned ones). A word listed under Avoid, or a Deprecated term, leads to the term to use.
- `governing` maps each path to a bounded context with the globs in `.domain/config.json`, says which glob matched, and lists that bounded context's live rows plus those that span contexts.

They read a local mirror: one SQLite file, `mirror.db`, beside the session caches. `full` rewrites it at session start and `delta` adds the rows it finds changed. A command that finds the mirror missing or older than the delta interval syncs it first. If Notion can't be reached, it answers from the mirror it has and says when that was synced. The mirror holds what the index reads (titles, statuses, definitions, summaries, a finding's evidence, source and date, and links), never page bodies, so a page is still fetched by ID before acting on it.

**Delta.** `delta` asks Notion at most once per interval (5 minutes by default), and only for rows edited since its last check. Within the interval it makes no request at all. It prints the lines that changed, or nothing. Per-session state lives outside every repository, in the user's cache directory:

- Linux: `$XDG_CACHE_HOME`, or `~/.cache` if that isn't set;
- macOS: `~/Library/Caches`.

Files go under `domain-index/<project>-<hash>/<session id>.json`, and `DOMAIN_CACHE_DIR` overrides the location. It's only a cache: everything in it comes from Notion and is rebuilt every session. Files older than 14 days are deleted. If the cache can't be written, the index still prints and ends with a note saying changes won't be reported before each prompt that session.

**Budget.** About 3,000 tokens by default, and never more than 9,500 characters, because Claude Code passes at most 10,000 characters of hook output to the model and saves anything longer to a file. When the index is over budget it shortens glossary definitions first, then replaces the tier-2 titles with counts and the `context` command. Words to avoid stay, even with the definitions left out. It says so in the index itself, and `--stats` reports the sizes. Token counts are estimated as characters ÷ 3.5.

**Failure never blocks a session.**
- With no token, or outside a configured project, the hooks print nothing.
- If Notion is unreachable or slow, `full` gives up after 3 seconds in total, prints one line saying the index is unavailable, and exits 0.
- A failing `delta` says so once per session.
- The program honours `HTTPS_PROXY` and `NO_PROXY`.

**Token.** Create an internal integration in Notion (Settings → Connections → Develop or manage integrations) with only the **Read content** capability. Add it to the dashboard page under ••• → Connections, so its child databases inherit access. Then put the secret in your shell profile, never in a file the repository tracks:

```sh
export NOTION_TOKEN=…
```

`--doctor` checks the token, the proxy, each database and the bounded-context mapping.

**Nothing goes to memory.** Index content is regenerated every session, which is why it can't go stale. Agents never copy it into memory files or the repository. Memory may hold only a pointer: "the domain index is injected at session start".

**API.** The program uses Notion API version `2026-03-11` and its data source endpoints: retrieve a data source, and query a data source with `filter_properties`.

### Project config

`.domain/config.json`, written by setup. A team that keeps it out of its repository has it at `~/.domain/projects/<the checkout's real path>/config.json` instead; the program looks there once it reaches the repository's root without finding one in the project.

```json
{
  "product": "Online Orders",
  "tokenEnv": "NOTION_TOKEN",
  "notion": {
    "dashboard": { "url": "https://www.notion.so/…" },
    "contextMap": { "url": "https://www.notion.so/…" },
    "dataModels": { "url": "https://www.notion.so/…" },
    "workingRules": { "url": "https://www.notion.so/…" },
    "databases": {
      "glossary": { "url": "https://www.notion.so/…", "dataSourceId": "…" },
      "decisions": { "url": "https://www.notion.so/…", "dataSourceId": "…" },
      "openQuestions": { "url": "https://www.notion.so/…", "dataSourceId": "…" },
      "requirements": { "url": "https://www.notion.so/…", "dataSourceId": "…" },
      "findings": { "url": "https://www.notion.so/…", "dataSourceId": "…" }
    }
  },
  "index": { "budgetTokens": 3000, "maxChars": 9500, "deltaIntervalMinutes": 5, "timeoutMs": 3000 },
  "boundedContexts": {
    "Payments": { "paths": ["src/payments/**"], "branch": ["billing"] }
  }
}
```

`findings` is optional, so a config from before Findings keeps working; the other four databases are required.

`tokenEnv` names the environment variable that holds the token. It must contain NOTION: the config is committed, so the program refuses any other name rather than send some other secret to Notion.

`branch` is optional: extra words that mark a branch as belonging to that bounded context. Names and keywords match only as whole words between `/`, `-`, `_` or `.`, so `ship` matches `fix/ship-dates` but not `feature/relationships`.

### Claude Code and Codex

| | Claude Code | Codex |
|---|---|---|
| Plugin manifest | `.claude-plugin/plugin.json` | `.codex-plugin/plugin.json` |
| Marketplace | `.claude-plugin/marketplace.json` | `.agents/plugins/marketplace.json` |
| Skill | `skills/domain/SKILL.md` | the same file |
| Hooks | `hooks/hooks.json`, with `${CLAUDE_PLUGIN_ROOT}` | `hooks/codex-hooks.json`, with `${PLUGIN_ROOT}` |
| SessionStart output reaches the model | yes: plain stdout is added as context | yes, according to Codex's hook docs: plain stdout is added as developer context |
| UserPromptSubmit output reaches the model | yes | yes, according to the same docs |
| Output size limit | 10,000 characters, then saved to a file with a 2,000-character preview | about 2,500 tokens by default, then saved to a file; `codex-hooks.json` raises it to 3,500 with `additionalContextLimit` |
| Hooks need approval | no | yes: review and trust them in `/hooks` |

So far the hooks have been run only in Claude Code. They're configured for Codex from its current documentation, but they haven't been run in a Codex session.

## Recall test

There's no vector search. The data is small and already tagged, the glossary needs exact matching, and a model can scan a list of titles for meaning. Instead, `evals/recall/` checks whether tier 2 holds what mattered.

Each case in `evals/recall/cases/` is a ticket, the branch and paths someone would work on, and the decision IDs that mattered. The command works out the bounded contexts the way the index does, then reports how many of those decisions are in the titles the index would load:

```sh
bin/domain-index recall --config path/to/.domain/config.json [--cases evals/recall/cases] [--json]
```

It also reports each bounded context's tier-2 size against the budget. Two signals mean it's time to add an embedded index (sqlite-vec or LanceDB, combining keyword and vector search, rebuilt by the same sync): a falling score, or one bounded context outgrowing the budget. The three example cases use the made-up online-orders domain in `internal/mocknotion/fixture.go`, and one of them misses on purpose, to show what a miss looks like.

## Development

```sh
go test ./...                               # against a mock Notion API; needs Go (the version in go.mod) and git
go run ./cmd/mock-notion --port 8787        # the mock, for trying the program by hand
DOMAIN_NOTION_API_BASE=http://127.0.0.1:8787/v1 NOTION_TOKEN=mock-token \
  go run ./cmd/domain-index full --stats
claude plugin validate .
```

`DOMAIN_NOTION_API_BASE` exists for the mock and tests. `DOMAIN_CONFIG` points the program at a config outside the usual `.domain/config.json`. `DOMAIN_CACHE_DIR` moves the cache; the tests point it at a temporary directory. `DOMAIN_INDEX_BIN` makes the launcher run a program you built yourself (`go build -o /tmp/domain-index ./cmd/domain-index`) instead of a downloaded one.

### The program

`domain-index` is written in Go and built into one file per platform (macOS and Linux, Intel and ARM), with SQLite compiled in, so nothing else has to be installed.

- **Download.** `bin/domain-index` downloads the file for your machine from this repository's GitHub release `v<bin/VERSION>`, the first time a session starts in a configured project or an agent runs a command. It keeps it in the cache directory, under `domain-index/bin/`. A hook in a project with no config, in the project or in `~/.domain/projects`, downloads nothing, and `delta` never downloads, so a prompt never waits for it.
- **Checksums.** The launcher runs a download only if its SHA-256 matches `bin/checksums.txt`, which is committed with the plugin. What runs is therefore fixed by the plugin commit you installed, not by what a release holds later.
- **If it can't be downloaded**, the session-start hook says so in one line and exits 0, like every other failure.

To release: set the version in `bin/VERSION` and both plugin manifests, run `scripts/build-release.sh` (it builds all four files into `dist/` and rewrites `bin/checksums.txt`), commit, and push the tag `v<version>`. The release workflow builds again, fails if its files differ from the committed checksums, and publishes them. The build is reproducible, so it gives the same bytes on any machine.

### Known limits

- `delta` can't see a row moved to the trash, because Notion's query leaves trashed rows out. The next `full` (at session start, resume or compaction) drops it.
- The local mirror holds only Open questions after a `full`, as the index does, and keeps a trashed row until the next `full` or sync.
- Notion rounds `last_edited_time` to the minute, so `delta` looks back an extra minute and drops duplicates.
- A Glossary set up before its rows linked to each other still works: the index reads Replaces as text or as a link, and leaves out what the missing columns would add. `--doctor` says so, and running setup again adds the columns.
- Column descriptions, synced relation names and the unique ID prefixes are created through the Notion MCP's SQL-style schema tools. If a future MCP rejects one, setup says which property to add by hand.

## Layout

```
.claude-plugin/       Claude Code plugin and marketplace manifests
.codex-plugin/        Codex plugin manifest
.agents/plugins/      Codex marketplace
skills/domain/        SKILL.md and references/ (schemas, setup, working rules, page templates, agent snippet)
hooks/                hook configuration for each tool
bin/                  domain-index (the launcher the hooks run), VERSION and checksums.txt for the program it downloads
cmd/domain-index/     the program: index and hooks, local mirror (search, term, governing), recall, and its tests
cmd/mock-notion/      runs the mock Notion API by hand
internal/mocknotion/  mock Notion API and the online-orders fixture
scripts/              build-release.sh
evals/recall/         recall cases
```
