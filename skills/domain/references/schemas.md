# Database schemas

Five databases, each a child of the dashboard page. They're listed everywhere in this order: Glossary, Decisions, Open questions, Requirements, Findings. Every property gets the description below written into Notion as well, so people see it in the property's settings.

Property names are part of the interface. People's views, dashboards and automations depend on them, so a rename is a decision, announced to whoever builds on the databases. Write "Bounded context" in full, never "Context".

In the tables, *the team's bounded contexts* means the names the person gave during setup, in their order.

## Glossary

One row per word, event or role. Rows link to each other, so the Glossary is a small map of the domain as well as a list: what a word's definition is built from, what happens to it, and what it replaced.

| Property | Type | Description |
|---|---|---|
| Term | Title | The word, as users say it |
| Kind | Select: Term, Event, Role | What kind of word it is |
| Bounded context | Select: the team's bounded contexts, plus "Spans contexts" and "Outside the system" | The bounded context the word belongs to. Spans contexts is for a word that means the same thing in every bounded context |
| Definition | Text | One or two sentences, in the user's frame |
| Refers to / Referred to by | Two-way relation to itself | The other glossary rows the Definition names |
| About / Events | Two-way relation to itself | On an Event: the term it happens to. Events, on that term, lists everything that happens to it |
| Avoid | Text | Other words people say for the same thing, which the code and the product don't use. Separated by commas |
| *A language's name*, one column per extra language | Text | The word users see in that language. Product decides it. Only when the product is shown in more than one language |
| Status | Status: Proposed (default), Agreed, Deprecated | Proposed by anyone; Agreed only in the regular review; Deprecated keeps the old word with its date |
| Source | Select: Interview, Product, Engineering, Event storming, Backlog | Where the word came from |
| Replaces / Replaced by | Two-way relation to itself | The Deprecated row this one replaces |
| Decision record | Relation to Decisions | The decision that changed this row |
| Changed by / Changed on | Last edited by / Last edited time | |

The links say that two words are connected, and nothing more. The Glossary holds no attributes, types or cardinality: a second schema would drift from the code. How entities relate, and how many of each, is on the Data models page; the tables and columns are in the code.

## Decisions

One page per decision.

| Property | Type | Description |
|---|---|---|
| Decision | Title | Short title of the decision |
| ADR | Unique ID, prefix `{PREFIX}-ADR` | Create it with the database: the API can't add an ID property later, and a dropped one can only be restored by hand |
| Summary | Text | One line, written for search: what was decided and the key terms someone would look for. No rationale |
| Status | Status: Proposed (default), Accepted, Deprecated, Superseded | Only a person marks a decision Accepted |
| Built | Select: Not built, Partly, Built | Whether what it describes exists yet. Separate from Status. Empty for a decision that isn't something you build |
| Bounded context | Multi-select: the team's bounded contexts, plus Spans contexts | Which bounded contexts it touches |
| Team | Multi-select: Product, Engineering | Engineering alone for a purely technical choice; add Product when it changes what users see, do or call things |
| Depends on / Enables | Two-way relation to itself | Link only when reversing the other decision would force this one to be re-decided |
| Supersedes / Superseded by | Two-way relation to itself | |
| Glossary rows | Relation, synced with the Glossary's Decision record | |
| Decided by, Decided on, Created | Person, Date, Created time | |

## Open questions

One row per question that has to be answered before a requirement can be agreed or a bounded context settled.

| Property | Type | Description |
|---|---|---|
| Question | Title | The question, as one sentence |
| OQ | Unique ID, prefix `{PREFIX}-OQ` | |
| Status | Status: Open (default), Answered, Dropped | Open until answered; Dropped when it no longer matters. Answered and Dropped questions are kept |
| Answer | Text | The answer, who gave it and when |
| Answered on | Date | |
| Owner | Person | Who is finding the answer |
| Provenance | Text | Who raised it, when, and where, with a link if there is one |
| Bounded context | Multi-select, as on Decisions | |
| Requirements | Two-way relation to Requirements, shown there as Questions | The requirements the answer affects |
| Decision | Relation to Decisions | The decision that answered it, when the answer was one |
| Counts as open | Formula: 1 while Status is Open, else 0 | Lets Requirements count open questions. Notion's formulas can't filter a relation by the related row's Status, so the count is a rollup of this |
| Created | Created time | |

## Requirements

One page per functional requirement: something the product must do for the people who use it.

| Property | Type | Description |
|---|---|---|
| Requirement | Title | A short name for what the product must do |
| REQ | Unique ID, prefix `{PREFIX}-REQ` | |
| Plain English | Text | What it means, as simply as possible and with no jargon, so anyone could follow it |
| Precise statement | Text | The requirement in precise technical English: exact, testable, in glossary terms (Agreed or Proposed) |
| Source | Select: Interview, Meeting, Product, Customer, Legacy system, Regulation, Engineering, Backlog | What kind of source it came from. Leave out Legacy system if there isn't one |
| Provenance | Text | Who asked for it or where it came from, when, and a link if there is one |
| Bounded context | Multi-select, as on Decisions | |
| Status | Select: Proposed, Agreed, Deferred, Dropped, Superseded | Proposed when recorded; only a person changes it |
| Built | Select: Not built, Partly, Built | As on Decisions |
| Decisions | Relation to Decisions | Decisions that shape or implement it |
| Glossary terms | Relation to Glossary | Glossary rows it uses |
| Tracker links | Text, named after the tracker (for example "Linear tickets") | The tickets that build it, as links |
| Questions | The other side of Open questions' Requirements relation | |
| Open questions | Rollup: sum of Counts as open, through Questions | How many of its questions are still open |
| Created | Created time | |

## Findings

One row per observation about the world the product is built for: how a legacy system really stores something, what a customer's data shows, what a vendor's file contains. A finding says what was seen, where and when, so that when it turns out wrong, the decisions, questions and terms that leaned on it can be found.

The other databases hold choices: the Glossary what a word means, Decisions what was decided and why, Requirements what the product must do. Open questions hold what only a person can answer. A finding is none of these. It can be wrong, and it never defines a term or makes a decision.

| Property | Type | Description |
|---|---|---|
| Finding | Title | One sentence stating what was observed, specific enough to check: "18 of 81 ranches have no lots", not "lots are rare" |
| FND | Unique ID, prefix `{PREFIX}-FND` | |
| Evidence | Text | The numbers or quotes that support it. Longer evidence (query results, tables, excerpts) goes in the page body |
| Source | Text | Where it was observed, precisely enough to look again: a table and column, a file path and branch, a URL, or who said it (a teammate by name, anyone else by role) |
| Checked on | Date | When it was observed, or last checked and found to hold |
| Status | Select: Observed, Inferred, Confirmed, Overturned | Observed: seen directly in data or code. Inferred: a reading of what was seen. Confirmed: a person with authority said so; only a person sets it. Overturned: shown wrong; the row is kept and Corrected by links what replaced it |
| Bounded context | Multi-select, as on Decisions | |
| Glossary terms | Two-way relation to Glossary, shown there as Findings | The glossary rows whose meaning depends on it |
| Decisions | Two-way relation to Decisions, shown there as Findings | The decisions that rest on it |
| Open questions | Two-way relation to Open questions, shown there as Findings | The questions it bears on. It may suggest an answer; a person still gives it |
| Corrects / Corrected by | Two-way relation to itself | On a new finding: the Overturned one it replaces |
| Found by | Text | Who found it: a person, or an agent and the person it was working with |
| Created | Created time | |

The page body holds longer evidence: query results, tables, excerpts. In the body and in every property, counts, IDs and roles only: never names, contact details or account details of customers or users, and never a copy of their records.

## Creating them through the Notion MCP

The Notion MCP's create-database tool takes a `CREATE TABLE` statement, and its update-data-source tool takes `ADD COLUMN` statements. Column names are double-quoted, options and descriptions single-quoted, and a single quote inside a description is doubled (`user''s`). `COMMENT '…'` writes the property's description. Read the tools' current descriptions before you start: if their syntax has changed, follow it and keep the names, types, options and descriptions below.

Create the databases in this order, because relations need their target to exist first. Each result returns the data source ID in a `<data-source url="collection://…">` tag; keep all five.

### Placeholders

- `{BC}`: the team's bounded contexts as options, colors cycling through blue, green, purple, orange, pink, brown, red, yellow. For example `'Catalog':blue, 'Ordering':green, 'Payments':purple`.
- `{DECISIONS}`, `{GLOSSARY}`, `{REQUIREMENTS}`, `{OPEN_QUESTIONS}`, `{FINDINGS}`: data source IDs from earlier steps, as `collection://…`.
- `{TRACKER}`: the links column's name, named after the issue tracker: "Linear tickets", "Jira issues", "GitHub issues". "Tracker links" if they have none.
- `{PREFIX}`: the prefix for row IDs the person chose in setup's first step, for example `SHOP`, so that Decisions' IDs read `SHOP-ADR-12`. A unique ID prefix can belong to only one data source per workspace, so never use a bare `ADR`, `OQ`, `REQ` or `FND`. The property names stay ADR, OQ, REQ and FND whatever the prefix.
- `{SOURCE_LEGACY}`: `'Legacy system':brown, ` when they're replacing a legacy system, otherwise nothing.
- `{LANGUAGES}`: one line per extra language the product is shown in, named after the language, for example `"Spanish" RICH_TEXT COMMENT 'The word users see in Spanish. Product decides it',`. Nothing when there's only one language.

### 1. Decisions

Title "Decisions". Description: "One page per decision: what was decided and why."

```sql
CREATE TABLE (
  "Decision" TITLE COMMENT 'Short title of the decision',
  "ADR" UNIQUE_ID PREFIX '{PREFIX}-ADR' COMMENT 'Create it with the database: the API can''t add an ID property later, and a dropped one can only be restored by hand',
  "Summary" RICH_TEXT COMMENT 'One line, written for search: what was decided and the key terms someone would look for. No rationale',
  "Status" STATUS('Proposed':yellow:to_do, 'Accepted':green:complete, 'Deprecated':gray:complete, 'Superseded':brown:complete) COMMENT 'Only a person marks a decision Accepted',
  "Built" SELECT('Not built':gray, 'Partly':yellow, 'Built':green) COMMENT 'Whether what it describes exists yet. Separate from Status. Empty for a decision that isn''t something you build',
  "Bounded context" MULTI_SELECT({BC}, 'Spans contexts':gray) COMMENT 'Which bounded contexts it touches',
  "Team" MULTI_SELECT('Product':purple, 'Engineering':blue) COMMENT 'Engineering alone for a purely technical choice; add Product when it changes what users see, do or call things',
  "Decided by" PEOPLE,
  "Decided on" DATE,
  "Created" CREATED_TIME
)
```

Then, on the new data source, add the two self-relations in one call:

```sql
ADD COLUMN "Depends on" RELATION('{DECISIONS}', DUAL 'Enables' 'enables') COMMENT 'Link only when reversing the other decision would force this one to be re-decided';
ADD COLUMN "Supersedes" RELATION('{DECISIONS}', DUAL 'Superseded by' 'superseded_by')
```

### 2. Glossary

Title "Glossary". Description: "One row per word, event or role, in the words the people who use the product use."

```sql
CREATE TABLE (
  "Term" TITLE COMMENT 'The word, as users say it',
  "Kind" SELECT('Term':blue, 'Event':orange, 'Role':purple) COMMENT 'What kind of word it is',
  "Bounded context" SELECT({BC}, 'Spans contexts':gray, 'Outside the system':gray) COMMENT 'The bounded context the word belongs to. Spans contexts is for a word that means the same thing in every bounded context',
  "Definition" RICH_TEXT COMMENT 'One or two sentences, in the user''s frame',
  "Avoid" RICH_TEXT COMMENT 'Other words people say for the same thing, which the code and the product don''t use. Separated by commas',
  {LANGUAGES}
  "Status" STATUS('Proposed':yellow:to_do, 'Agreed':green:complete, 'Deprecated':gray:complete) COMMENT 'Proposed by anyone; Agreed only in the regular review; Deprecated keeps the old word with its date',
  "Source" SELECT('Interview':blue, 'Product':purple, 'Engineering':orange, 'Event storming':pink, 'Backlog':gray) COMMENT 'Where the word came from',
  "Decision record" RELATION('{DECISIONS}', DUAL 'Glossary rows') COMMENT 'The decision that changed this row',
  "Changed by" LAST_EDITED_BY,
  "Changed on" LAST_EDITED_TIME
)
```

If the tool rejects `LAST_EDITED_BY`, create the database without it and add it afterwards with `ADD COLUMN "Changed by" LAST_EDITED_BY`. If that fails too, tell the person to add a "Last edited by" property named "Changed by" by hand.

Then, on the new data source, add the three links between glossary rows in one call:

```sql
ADD COLUMN "Refers to" RELATION('{GLOSSARY}', DUAL 'Referred to by' 'referred_to_by') COMMENT 'The other glossary rows the Definition names';
ADD COLUMN "About" RELATION('{GLOSSARY}', DUAL 'Events' 'events') COMMENT 'On an Event: the term it happens to';
ADD COLUMN "Replaces" RELATION('{GLOSSARY}', DUAL 'Replaced by' 'replaced_by') COMMENT 'The Deprecated row this one replaces'
```

### 3. Requirements

Title "Requirements". Description: "One page per functional requirement: something the product must do for the people who use it."

```sql
CREATE TABLE (
  "Requirement" TITLE COMMENT 'A short name for what the product must do',
  "REQ" UNIQUE_ID PREFIX '{PREFIX}-REQ',
  "Plain English" RICH_TEXT COMMENT 'What it means, as simply as possible and with no jargon, so anyone could follow it',
  "Precise statement" RICH_TEXT COMMENT 'The requirement in precise technical English: exact, testable, in glossary terms (Agreed or Proposed)',
  "Source" SELECT('Interview':blue, 'Meeting':green, 'Product':purple, 'Customer':orange, {SOURCE_LEGACY}'Regulation':red, 'Engineering':pink, 'Backlog':gray) COMMENT 'What kind of source it came from',
  "Provenance" RICH_TEXT COMMENT 'Who asked for it or where it came from, when, and a link if there is one',
  "Bounded context" MULTI_SELECT({BC}, 'Spans contexts':gray) COMMENT 'Which bounded contexts it touches',
  "Status" SELECT('Proposed':yellow, 'Agreed':green, 'Deferred':blue, 'Dropped':gray, 'Superseded':brown) COMMENT 'Proposed when recorded; only a person changes it',
  "Built" SELECT('Not built':gray, 'Partly':yellow, 'Built':green) COMMENT 'Whether what it describes exists yet. Separate from Status',
  "Decisions" RELATION('{DECISIONS}') COMMENT 'Decisions that shape or implement it',
  "Glossary terms" RELATION('{GLOSSARY}') COMMENT 'Glossary rows it uses',
  "{TRACKER}" RICH_TEXT COMMENT 'The tickets that build it, as links',
  "Created" CREATED_TIME
)
```

### 4. Open questions

Title "Open questions". Description: "Questions that have to be answered before a requirement can be agreed or a bounded context settled."

```sql
CREATE TABLE (
  "Question" TITLE COMMENT 'The question, as one sentence',
  "OQ" UNIQUE_ID PREFIX '{PREFIX}-OQ',
  "Status" STATUS('Open':yellow:to_do, 'Answered':green:complete, 'Dropped':gray:complete) COMMENT 'Open until answered; Dropped when it no longer matters. Answered and Dropped questions are kept',
  "Answer" RICH_TEXT COMMENT 'The answer, who gave it and when',
  "Answered on" DATE,
  "Owner" PEOPLE COMMENT 'Who is finding the answer',
  "Provenance" RICH_TEXT COMMENT 'Who raised it, when, and where, with a link if there is one',
  "Bounded context" MULTI_SELECT({BC}, 'Spans contexts':gray) COMMENT 'Which bounded contexts it touches',
  "Requirements" RELATION('{REQUIREMENTS}', DUAL 'Questions') COMMENT 'The requirements the answer affects',
  "Decision" RELATION('{DECISIONS}') COMMENT 'The decision that answered it, when the answer was one',
  "Counts as open" FORMULA('if(prop("Status") == "Open", 1, 0)') COMMENT 'Lets Requirements count open questions. Notion''s formulas can''t filter a relation by the related row''s Status, so the count is a rollup of this',
  "Created" CREATED_TIME
)
```

### 5. Requirements: the rollup

Once Open questions exists, Requirements has its Questions relation. Add the count:

```sql
ADD COLUMN "Open questions" ROLLUP('Questions', 'Counts as open', 'sum') COMMENT 'How many of its questions are still open'
```

### 6. Findings

Title "Findings". Description: "What the team has observed about the world it builds for, with the evidence and where it came from."

```sql
CREATE TABLE (
  "Finding" TITLE COMMENT 'One sentence stating what was observed, specific enough to check: "18 of 81 ranches have no lots", not "lots are rare"',
  "FND" UNIQUE_ID PREFIX '{PREFIX}-FND',
  "Evidence" RICH_TEXT COMMENT 'The numbers or quotes that support it. Longer evidence (query results, tables, excerpts) goes in the page body',
  "Source" RICH_TEXT COMMENT 'Where it was observed, precisely enough to look again: a table and column, a file path and branch, a URL, or who said it (a teammate by name, anyone else by role)',
  "Checked on" DATE COMMENT 'When it was observed, or last checked and found to hold',
  "Status" SELECT('Observed':blue, 'Inferred':yellow, 'Confirmed':green, 'Overturned':gray) COMMENT 'Observed: seen directly in data or code. Inferred: a reading of what was seen. Confirmed: a person with authority said so; only a person sets it. Overturned: shown wrong; the row is kept and Corrected by links what replaced it',
  "Bounded context" MULTI_SELECT({BC}, 'Spans contexts':gray) COMMENT 'Which bounded contexts it touches',
  "Glossary terms" RELATION('{GLOSSARY}', DUAL 'Findings') COMMENT 'The glossary rows whose meaning depends on it',
  "Decisions" RELATION('{DECISIONS}', DUAL 'Findings') COMMENT 'The decisions that rest on it',
  "Open questions" RELATION('{OPEN_QUESTIONS}', DUAL 'Findings') COMMENT 'The questions it bears on. It may suggest an answer; a person still gives it',
  "Found by" RICH_TEXT COMMENT 'Who found it: a person, or an agent and the person it was working with',
  "Created" CREATED_TIME
)
```

Then, on the new data source, add the link between findings:

```sql
ADD COLUMN "Corrects" RELATION('{FINDINGS}', DUAL 'Corrected by' 'corrected_by') COMMENT 'On a new finding: the Overturned one it replaces'
```

## Checking a database against this file

Fetch each data source and check, for every property above: the name, the type, every option in order, the description, and for relations the target and the synced property on the other side (the Findings column on the Glossary, Decisions and Open questions is the other side of Findings' relations). Status options must sit in the right groups (Proposed and Open in To-do, the rest in Complete) so that the first one is the default. Report anything that differs. Add a missing property with `ADD COLUMN`. Never drop and recreate a unique ID, and never fix an option's name through the API: ask a person to rename it in Notion's property settings.

### A Glossary from an earlier setup

An earlier version of this file had no links between glossary rows. On such a Glossary:

- **Refers to, About and Avoid are missing.** Add Refers to and About with the first two of the Glossary's `ADD COLUMN` statements above, and Avoid with this one:

  ```sql
  ADD COLUMN "Avoid" RICH_TEXT COMMENT 'Other words people say for the same thing, which the code and the product don''t use. Separated by commas'
  ```

  They start empty; filling them in is ordinary glossary work, done by the rules for writing a row.
- **Replaces is text.** Ask the person before changing it, because changing a property's type drops its text. Query the rows where Replaces is filled and note each row and its text. Change the type with `ALTER COLUMN "Replaces" SET RELATION('{GLOSSARY}', DUAL 'Replaced by' 'replaced_by')`, then link each of those rows to the row for its old word. If an old word has no row, tell the person; don't create one for them.
- **Bounded context has no "Spans contexts" option.** Ask the person to add it in Notion's property settings, above "Outside the system". Adding an option through the API means listing every existing one again, and one left out or misspelled is removed from every row that has it.

The session index reads either form of Replaces, and works without the new columns.

### A setup from before Findings

An earlier version of this file had four databases. When the dashboard has the other four and no Findings, create Findings with step 6 above, with the prefix the person chose (`{PREFIX}-FND`) even if the other databases' IDs have a bare one: those keep theirs. It adds a Findings column to the Glossary, Decisions and Open questions as the other side of its relations, and touches nothing else in them. Then, as setup does: add its data source to the project config, where setup wrote it (`.domain/config.json`, or under `~/.domain/projects`), update the Working rules page (below), and print the whole snippet again for the person to replace the old one in AGENTS.md or CLAUDE.md, since its Open questions line changes too. The session index works without Findings, and `--doctor` says it's missing.

The Working rules page already exists, and people may have edited it, so never replace it. Fetch it, then add the "Findings" section from `working-rules.md`, with its placeholders filled, after the Requirements section, leaving every other block as it is. Its Open questions section still says a probable answer goes in Answer: show the person that bullet and the new one from `working-rules.md`, and change it only if they agree.
