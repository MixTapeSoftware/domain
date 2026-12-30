# Data models page

One page, "Data models", holding every bounded context's conceptual entity-relationship diagram, one section each. The team fills them in as bounded contexts are built. Setup creates the page, with an empty section per bounded context, from the templates below. Written in Notion-flavored Markdown.

What goes in a bounded context's section:

- entities named with Glossary terms, never table names. A name that isn't in the Glossary yet gets a Proposed row first;
- their relationships and cardinality, as a Mermaid `erDiagram`. The Glossary's Refers to links say only that two terms are connected; this page says how, and how many of each;
- which bounded context owns each entity, and where an entity keeps only another bounded context's ID;
- optionally, two columns under the diagram: "Built in the product" and, for a team replacing a legacy system, "In the legacy system".

What doesn't: tables, columns or types. The code's migrations are the source of truth for the schema, and a copy in Notion goes stale with the next migration. Anyone who wants the physical schema drawn generates it from the code.

## Page

Title: "Data models".

````markdown
Checked against main at {COMMIT} on {DATE}

<callout icon="🧱" color="gray_bg">
One conceptual entity-relationship diagram per bounded context, in Glossary words. No tables, columns or types: the code's migrations are the source of truth for the schema, and a copy here would go stale with the next migration. To see the physical schema, generate it from the code. How the bounded contexts behave and connect is on the <mention url="{CONTEXT_MAP_URL}">Context map</mention>.
</callout>

{ONE "BOUNDED CONTEXT SECTION" PER BOUNDED CONTEXT, IN THE TEAM'S ORDER}
````

## Bounded context section

Mermaid entity names can't contain spaces: write a multi-word glossary term with hyphens (Order-line for "Order line"). Keep the diagram small and top to bottom.

````markdown
## {BC}

```mermaid
erDiagram
  {ENTITY_A} ||--o{ {ENTITY_B} : "{relationship}"
```

| Entity | Owned by | Notes |
|---|---|---|
| Nothing recorded yet | | |

{ONLY IF THE PERSON WANTS THEM: the two columns below}

<columns>
<column>
**Built in the product**

- Nothing yet
</column>
<column>
**In the legacy system**

- Not mapped yet
</column>
</columns>
````

Leave out the "In the legacy system" column when there's no legacy system.

## When the page gets long

Keep every bounded context on this one page while it holds about 50 entities or fewer in all: one page is easier to read side by side, and to search. Past that, ask the person whether to split it, since it moves what people read. To split it, give each bounded context a child page of Data models titled "{BC} data model", holding that section with the "Checked" line at its top, and leave under each heading on Data models only a mention of its child page. Then point the Context map's data model links at the child pages.

A Data models page with a child page per bounded context comes from an earlier setup, or from a split: leave it that way, and fill in the child pages.

## Worked example (for reference only)

Ordering, in a made-up online shop:

````markdown
```mermaid
erDiagram
  Customer ||--o{ Order : places
  Order ||--|{ Order-line : contains
  Product ||--o{ Order-line : "appears in"
```

| Entity | Owned by | Notes |
|---|---|---|
| Order | Ordering | |
| Order-line | Ordering | Keeps only the Product's ID; Catalog owns Product |
| Customer | Outside the system | Ordering keeps only the Customer's ID |
| Product | Catalog | Shown here for the relationship only |
````
