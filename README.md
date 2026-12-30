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

The plugin is only instructions and templates. There is no program to download, no hook and no Notion token: agents read and write through the Notion MCP, with each person's own login.

## What you need

- **The Notion MCP**, connected in your agent. Use Notion's hosted server (`https://mcp.notion.com/mcp`) or Notion's own plugin. The skill reads and writes Notion only through it. If it isn't connected, the skill says so and stops; it never falls back to local files.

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

Then open `/plugins` in Codex, install **domain** from the **domain-skill** marketplace, and start a new session. To turn the plugin on for a single repository, add this to that repository's `.codex/config.toml`:

```toml
[plugins."domain@domain-skill"]
enabled = true
```

## Set up the Notion side

In a session in your project, with the Notion MCP connected, ask:

> Use the domain skill to set up our glossary, decisions and requirements in Notion under https://www.notion.so/… (a page you can edit)

The skill asks these things before creating anything:
- the product's name;
- a short prefix for row IDs, with a suggestion made from the product's name. Notion lets an ID prefix belong to only one database in a workspace, so IDs read `SHOP-ADR-12`, `SHOP-REQ-7` rather than a bare `ADR-12`;
- its bounded contexts (it never invents them);
- your issue tracker, which names the Requirements links column ("Linear tickets", "Jira issues" and so on);
- whether you're replacing a legacy system;
- which code paths belong to each bounded context, for you to confirm.

It then creates:
- the dashboard page, with the five databases as its children;
- every property, with its description written into Notion;
- the relations between the databases;
- one Open questions view per bounded context;
- the Working rules, Context map and Data models pages.

Setup is safe to run twice. It finds what already exists under the parent page and reuses it. Run it again on a setup from before Findings to add that database; it then prints a new snippet to replace the old one.

When it finishes it:
- prints a snippet with the real Notion URLs and data source IDs, for you to paste into the project's `AGENTS.md` or `CLAUDE.md`;
- reminds you to switch each new Mermaid diagram to Preview from the block's menu, because Notion's API can't choose how a diagram is shown.

## How agents use it

The snippet in `AGENTS.md` or `CLAUDE.md` loads in every session. It holds the data source IDs, which code paths belong to which bounded context, and the rules in short; the skill holds the detail.

At the start of domain work, an agent finds its bounded context in the code paths table, then queries that context's glossary terms, open questions, decisions and requirements through the MCP. It fetches the full page before acting on a decision or requirement. Nothing is cached, so what it reads is what Notion holds at that moment.

This depends on the agent following its instructions: nothing puts the rows into a session automatically.

## Upgrading from 0.2

Version 0.2 had a program, `domain-index`, that put an index into each session. It needed a Notion API token, which many people can't create without an admin, so it's gone. To upgrade a project:

1. Run setup again. It reuses everything in Notion and prints a new snippet; replace the old one with it.
2. Delete `.domain/config.json`, or the project's folder under `~/.domain/projects`.
3. Remove `NOTION_TOKEN` and its Notion integration, if you made them only for this plugin.

## Claude Code and Codex

| | Claude Code | Codex |
|---|---|---|
| Plugin manifest | `.claude-plugin/plugin.json` | `.codex-plugin/plugin.json` |
| Marketplace | `.claude-plugin/marketplace.json` | `.agents/plugins/marketplace.json` |
| Skill | `skills/domain/SKILL.md` | the same file |

## Development

```sh
claude plugin validate .
```

Set the version in both plugin manifests for each release, so installed copies update.

Column descriptions, synced relation names and the unique ID prefixes are created through the Notion MCP's SQL-style schema tools. If a future MCP rejects one, setup says which property to add by hand.

## Layout

```
.claude-plugin/       Claude Code plugin and marketplace manifests
.codex-plugin/        Codex plugin manifest
.agents/plugins/      Codex marketplace
skills/domain/        SKILL.md and references/ (schemas, setup, working rules, page templates, agent snippet)
```
