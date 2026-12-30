---
name: domain
description: Use before naming anything in code (a class, type, table, field, event, endpoint or UI label), even in a one-line change; when asking what a domain word means, what it's related to or which word to use for something; when making a decision worth recording; when building something a decision or requirement describes; when a person asks to add or change a requirement; when raising an open question; before relying on, or after learning, something about a legacy system, a customer's data or another system's files; or when asked to set up a glossary, decision log and requirements in Notion. The team's shared language, decisions, open questions, requirements and findings live in five linked Notion databases (Glossary, Decisions, Open questions, Requirements, Findings); this skill reads them first and writes to them by the team's rules.
---

# Domain: shared language, decisions and requirements in Notion

A team keeps its shared vocabulary, the reasons behind its choices, the questions it still has to answer, what the product must do and what it has observed about the world it builds for in five linked Notion databases. People and agents read the same rows. Nothing is copied into the code repository: Notion is the only copy, so product people and domain experts without repository access can take part, and anyone can build views, dashboards and automations on it.

Every row is tagged with its **Bounded context** (subsystems with clear boundaries). Always write the column name in full, "Bounded context". "Context" alone is easy to misread as the context window.

This skill needs the Notion MCP. If its tools (search, fetch, create pages, query data sources) aren't available, say that the Notion MCP isn't connected and stop. Don't fall back to local files.

## Two modes

1. **Set up**: someone asks to create the databases and pages under a Notion page. Read `references/setup.md` and follow it. It uses `references/schemas.md` for the databases, `references/working-rules.md`, `references/context-map-template.md` and `references/data-models-template.md` for the pages, and `references/agents-snippet.md` for the project's instructions.
2. **Use**: the project's AGENTS.md or CLAUDE.md has the snippet that setup printed, with the Notion URLs and data source IDs. Follow the procedures below. Read `references/working-rules.md` when you need the full rule for a case below, and `references/schemas.md` for exact property names, types and options.

## The index in the session

The plugin's hooks put an index of the databases into each session: column names and options read live from Notion, every Agreed and Proposed glossary term with the words to avoid for it and what each event is about, every open question, counts per bounded context, and one line per decision and requirement for the bounded contexts you're working in. It updates as Notion changes.

- The index points to pages; it doesn't replace them. Before acting on a decision or requirement, fetch its page by the ID at the end of its line.
- To load the titles for another bounded context, run the command the index prints, for example `sh "<plugin>/bin/domain-index" context "Payments"`. The launcher sits at `../../bin/domain-index` from this skill's folder.
- The same command answers questions from a local copy of the databases, which it keeps in step with Notion:
  - `search "<text>"` lists matching rows from all of them, best match first. Narrow with `--type` (glossary, decisions, questions, requirements, findings), `--status` and `--context "<bounded context>"`; with a filter and no text it lists every row the filter allows. A finding's Evidence and Source are searched too, so a table or file name finds what was observed in it.
  - `term "<name>"` gives a glossary row with what it replaces, refers to and is referred to by, its events, the findings linked to it, and the decisions, requirements and open questions that use the word. A word in a row's Avoid, or a Deprecated term, leads to the term to use.
  - `governing <path>` lists the live decisions, requirements and open questions for the bounded context a file belongs to, plus those that span contexts.
- The local copy holds titles, definitions and summaries, not page bodies, and can be a few minutes behind Notion. It finds rows; it doesn't replace fetching the page before you act, or the Glossary query that confirms a term.
- If the index says it's unavailable, or isn't there, query Notion through the MCP instead.
- Never copy index content into memory files or the repository. It's regenerated each session, which is why it can't go stale. Memory may hold only a pointer: "the domain index is injected at session start".

## Before naming anything

Before naming anything in code (a class, type, table, field, event, endpoint or UI label), even in a one-line change:

1. Query the Glossary for the concept, filtered by Bounded context to the one you're working in, Spans contexts and Outside the system, and look in Avoid as well as Term: the word you had in mind may be one the team has ruled out. The index lists the current terms and their Avoid words; the query confirms the row's Status and Definition.
2. If an Agreed row exists, use the term exactly, in each layer's casing: Order Placed becomes `OrderPlaced` as an event and `order_placed` as a column. Don't shorten it, alias it or pluralize it differently. If your word is in a row's Avoid, use that row's term. If it's a Deprecated row, use the row in its Replaced by.
3. If only a Proposed row exists, use it and say in the PR that it's still Proposed.
4. If no row exists, add one: Term, Status Proposed, Kind, Bounded context, a one-sentence Definition in the user's frame (what it means to the people who use the product, not how it's stored), Source Engineering, and its links (see "The Glossary's links"). Then use it.
5. If a word covers two things the code has to keep apart, add a Proposed row for each half, leave the original row alone, and say so in the PR. Product names the halves.

A bounded context's public interface uses only its own glossary. A word from another bounded context goes through a translation layer or an explicit mapping. A word that means the same thing in every bounded context is tagged Spans contexts, and each bounded context may use it. If the team is replacing a legacy system, its table and column names never become glossary rows.

## The Glossary's links

Glossary rows link to each other, so a term comes with what it's built from, what happens to it and what it replaced:

- **Refers to** (other side: Referred to by): the other glossary rows its Definition names.
- **About** (other side: Events): on an Event, the term it happens to. Order Placed is About Order, and Order's Events lists everything that happens to an order.
- **Replaces** (other side: Replaced by): the Deprecated row this one replaces.
- **Avoid**: other words people say for the same thing, which the code and the product don't use.
- A column named after a language, such as "Spanish", when the product is shown in more than one: the word users see in that language.

Before building on a term, fetch its row and follow Refers to, Referred to by and Events one step. That tells you what the term is built from, what depends on it and what happens to it, in one read of each row.

Whenever you add a row or change a Definition:

1. Link every glossary term the Definition names in Refers to. A domain word in the Definition that has no row gets a Proposed row first, as in a requirement.
2. On an Event, set About to the term it happens to. If no term fits, leave it empty; don't add a term to fill it.
3. Add a word to Avoid only when a person has said it means the same thing as the term. If you can't tell whether a word is another name for a term or a thing of its own, raise an open question. Don't settle it with a new row or an Avoid entry.
4. Leave a language column empty unless a person gives you the word. Which word users see in another language is product's call.
5. For a rename, the old word stays as a Deprecated row and the new row's Replaces links to it.

The links say that two words are connected, and nothing more. Never add attributes, types or cardinality to the Glossary: how entities relate and how many of each is on the Data models page, and the tables and columns are in the code.

## Decisions

Write a decision when a word is split or merged, a boundary between bounded contexts moves, a bounded context's label changes, or the translation layer's scope changes, and for any other choice someone will ask "why?" about in a year.

1. Search the Summary column and the titles first. If a decision already covers it, don't decide it again. If one conflicts, propose a decision that supersedes it (Supersedes relation), never a quiet second one.
2. Create the page with Status left at Proposed: a short statement as the title, a one-line Summary written for search (what was decided and the key terms, no rationale), Bounded context, and Team (Engineering alone for a purely technical choice; add Product when it changes what users see, do or call things).
3. The body is one to three sentences: the context, what was decided, and why. Add "Considered options" or "Consequences" sections only when they earn their place.
4. Link Depends on only when reversing the other decision would force this one to be re-decided. A "see ADR-x" in the text is a dependency and belongs in the property.
5. A decision comes after the decisions it depends on, so ADR numbers read in dependency order. If you find a missing premise after the decisions that need it, record the premise, then ask the person before re-creating the dependent pages in order: a copy of an Accepted decision needs a person to mark it Accepted again. Gaps in the numbers are fine. Never drop or recreate the ADR property.

## Open questions

- Before building, read the open questions for the bounded context. Raise one your work depends on; don't settle it by picking a behavior in code.
- Add a question only a person can answer, as a row in Open questions (never in a page body): the question as one sentence, Provenance (who raised it, when, where, with a link), Bounded context, and the Requirements its answer affects. A question about the context map has a bounded context and no requirement. Leave Owner empty.
- Never answer a question yourself. If the code or the legacy system suggests an answer, add a row to Findings that says what you saw and where, link it to the question, and leave the question's Status at Open for a person to answer. A project set up before Findings has no Findings row in its AGENTS.md: there, write the probable answer in Answer, saying where you found it, and suggest running setup again to add Findings.
- Never delete a question. One that no longer matters is Dropped, by a person.

## Requirements

- Read the requirements for the bounded context before building.
- Add, change or remove a requirement only when a person explicitly asks. Not on your own initiative, even when a conversation, ticket, meeting note, legacy code or test suggests one. If you think a requirement is missing, wrong or out of date, say so and ask.
- When asked, record it as the person stated it, name them in Provenance, and ask about anything ambiguous rather than filling the gap. A requirement whose source can't be named isn't recorded.
- State it twice: Plain English that anyone could follow, and a Precise statement that says who, what, when and how much, with "must", numbers and limits, in glossary terms linked in Glossary terms. Proposed terms are fine: a requirement often uses a word before the review agrees it, and the links show which ones are still Proposed. A word with no row gets a Proposed row first.
- Page body: acceptance criteria first, as a numbered list a test could check; then a Mermaid diagram wherever a picture says it faster; no open questions (those are rows in Open questions, linked in Questions).
- Status starts and stays at Proposed. Only a person makes a requirement Agreed, Deferred or Dropped. A replacement is a new page; the old one becomes Superseded and names it.

## Findings

A finding is something observed about the world the product is built for: how a legacy system really stores something, what a customer's data shows, what a vendor's file contains. It records what was seen, where and when, so that when it proves wrong, what leaned on it can be found. It can be wrong, and it never defines a term or makes a decision: a meaning goes in the Glossary, a choice in Decisions, and what only a person can answer in Open questions.

- Before relying on something you believe about a legacy system or a customer's data, search Findings (`search --type findings "<words>"`, or a query). If there's a row, read its Status and Checked on before you build on it. An Inferred finding, or one checked long ago, may need checking again.
- When you learn something a decision, a question or a term depends on, add a finding: the Finding as one sentence specific enough to check ("18 of 81 ranches have no lots", not "lots are rare"), Evidence with the numbers or quotes, Source precise enough to look again (a table and column, a file path and branch, a URL, or who said it, by name for a teammate and by role for anyone else), Checked on today, Bounded context, Found by (you, and the person you're working with), and links to the glossary rows, decisions and open questions that depend on it. One observation per row. Longer evidence (query results, tables, excerpts) goes in the page body.
- Set Status to Observed when you saw it directly in data or code, and Inferred when it's your reading of what you saw. Only a person sets Confirmed.
- When you check a finding again and it still holds, update Checked on.
- When a finding proves wrong, set it to Overturned and keep it. Add the corrected finding as a new row, link it to the old one through Corrects, then check every decision, question and glossary row linked to the old one, and tell the person which may need revisiting. Don't change them yourself.
- A finding that suggests an answer to an open question is linked to it. The question stays Open for a person to answer.
- Never put a customer's or user's name, contact details, or account or order details in a finding: not in its title, Evidence, Source or page body. Use counts, IDs and roles, and never copy their records.

## Agreed is not built

- Read Built before relying on a decision or requirement. Status says what was agreed; Built says what exists.
- Set Built from what you can check in the repository, CI or a deploy, in the PR that builds it, and say so in the PR description. Partly means a "Built so far" section on the page says which part exists, the date it was checked, and "not confirmed" for anything you couldn't check.
- For a requirement, also add the ticket to its tracker links. The ticket links the requirement and says what it changes ("makes REQ-12 true for X"); it doesn't copy the requirement's text.

## What agents never do

- Write a local copy of these databases: no GLOSSARY.md, no docs/decisions/.
- Write a secret (a token, password, key or connection string) or personal data about customers or users (names, contact details, account or order details) to Notion: not in a row, a page, a finding's evidence or a Provenance. Say where it lives instead, such as "the limit is set in the payments service's config".
- Rename an Agreed term in code.
- Mark a term Agreed, a decision Accepted, a finding Confirmed, or a requirement anything beyond Proposed.
- Rename a select or multi-select option through the Notion API or MCP. That clears the option from every row that has it. Ask a person to rename it in Notion's property settings, which keeps the values. Renaming a whole property is safe, but property names are what people's views, dashboards and automations depend on, so a rename is a decision, announced to whoever builds on the databases.

## Working with Notion

- Fetch a database's data source before writing to it, and use its exact property names.
- Mermaid diagrams are plain Mermaid code blocks, kept small (few nodes, labels of a few words) and drawn top to bottom, because Notion scales them down to its narrow column. Never lay a diagram out side to side (`LR` or `RL`), and don't let a row fill up: in a top-to-bottom flowchart, nodes on the same level still sit side by side, so stack them with invisible links (`Ordering ~~~ Shipping`), one bounded context per row. Notion opens a new diagram in split view and the API can't change that: after creating or recreating one, tell the person to switch it to Preview from the block's menu. To change a diagram, edit its text in place rather than replacing the block; that may keep the view they chose, but it isn't guaranteed, so say so.
- When you fill in a page, keep its existing headings and structure. The Context map and Data models pages carry a "Checked" line: update it when you check them against the code.
- Data models holds every bounded context's diagram on one page, a section each. Once it holds more than about 50 entities, ask the person whether to split it into a child page per bounded context, as `references/data-models-template.md` describes.
