package mocknotion

// A made-up online-orders domain, used by the mock Notion server, the tests
// and the recall eval. Rows are listed in creation order, so unique IDs
// (ADR-1, OQ-1, REQ-1, FND-1, …) follow the order below. A relation's Extra names the
// database it links to, and rows give a relation's value as the titles of the
// rows it links to; the mock turns them into page IDs.

var BoundedContexts = []string{"Catalog", "Ordering", "Payments", "Shipping"}

var DataSourceIDs = map[string]string{
	"glossary":      "11111111-1111-4111-8111-111111111111",
	"decisions":     "22222222-2222-4222-8222-222222222222",
	"openQuestions": "33333333-3333-4333-8333-333333333333",
	"requirements":  "44444444-4444-4444-8444-444444444444",
	"findings":      "55555555-5555-4555-8555-555555555555",
}

// Databases is the order the fixture's databases are made in.
var Databases = []string{"glossary", "decisions", "openQuestions", "requirements", "findings"}

// Property is one column. Options holds a select's choices; Extra holds a unique
// ID's prefix, or the database a relation links to.
type Property struct {
	Name, Type string
	Options    []string
	Extra      string
}

type Database struct {
	Title      string
	Properties []Property
}

// Fields are a row's values by column name: a string, or a []string for a
// multi-select or a relation.
type Fields map[string]any

type Fixture struct {
	Schemas map[string]*Database
	Rows    map[string][]Fields
}

func bc(extra ...string) []string { return append(append([]string{}, BoundedContexts...), extra...) }

func list(v ...string) []string { return v }

// OnlineOrders gives a fresh copy of the fixture, for a test to change.
func OnlineOrders() *Fixture {
	return &Fixture{
		Schemas: map[string]*Database{
			"glossary": {Title: "Glossary", Properties: []Property{
				{Name: "Term", Type: "title"},
				{Name: "Kind", Type: "select", Options: list("Term", "Event", "Role")},
				{Name: "Bounded context", Type: "select", Options: bc("Spans contexts", "Outside the system")},
				{Name: "Definition", Type: "rich_text"},
				{Name: "Refers to", Type: "relation", Extra: "glossary"},
				{Name: "Referred to by", Type: "relation", Extra: "glossary"},
				{Name: "About", Type: "relation", Extra: "glossary"},
				{Name: "Events", Type: "relation", Extra: "glossary"},
				{Name: "Avoid", Type: "rich_text"},
				{Name: "Status", Type: "status", Options: list("Proposed", "Agreed", "Deprecated")},
				{Name: "Source", Type: "select", Options: list("Interview", "Product", "Engineering", "Event storming", "Backlog")},
				{Name: "Replaces", Type: "relation", Extra: "glossary"},
				{Name: "Replaced by", Type: "relation", Extra: "glossary"},
				{Name: "Decision record", Type: "relation", Extra: "decisions"},
				{Name: "Findings", Type: "relation", Extra: "findings"},
				{Name: "Changed by", Type: "last_edited_by"},
				{Name: "Changed on", Type: "last_edited_time"},
			}},
			"decisions": {Title: "Decisions", Properties: []Property{
				{Name: "Decision", Type: "title"},
				{Name: "ADR", Type: "unique_id", Extra: "ADR"},
				{Name: "Summary", Type: "rich_text"},
				{Name: "Status", Type: "status", Options: list("Proposed", "Accepted", "Deprecated", "Superseded")},
				{Name: "Built", Type: "select", Options: list("Not built", "Partly", "Built")},
				{Name: "Bounded context", Type: "multi_select", Options: bc("Spans contexts")},
				{Name: "Team", Type: "multi_select", Options: list("Product", "Engineering")},
				{Name: "Depends on", Type: "relation"},
				{Name: "Enables", Type: "relation"},
				{Name: "Supersedes", Type: "relation"},
				{Name: "Superseded by", Type: "relation"},
				{Name: "Glossary rows", Type: "relation"},
				{Name: "Findings", Type: "relation", Extra: "findings"},
				{Name: "Decided by", Type: "people"},
				{Name: "Decided on", Type: "date"},
				{Name: "Created", Type: "created_time"},
			}},
			"openQuestions": {Title: "Open questions", Properties: []Property{
				{Name: "Question", Type: "title"},
				{Name: "OQ", Type: "unique_id", Extra: "OQ"},
				{Name: "Status", Type: "status", Options: list("Open", "Answered", "Dropped")},
				{Name: "Answer", Type: "rich_text"},
				{Name: "Answered on", Type: "date"},
				{Name: "Owner", Type: "people"},
				{Name: "Provenance", Type: "rich_text"},
				{Name: "Bounded context", Type: "multi_select", Options: bc("Spans contexts")},
				{Name: "Requirements", Type: "relation"},
				{Name: "Decision", Type: "relation"},
				{Name: "Findings", Type: "relation", Extra: "findings"},
				{Name: "Counts as open", Type: "formula"},
				{Name: "Created", Type: "created_time"},
			}},
			"requirements": {Title: "Requirements", Properties: []Property{
				{Name: "Requirement", Type: "title"},
				{Name: "REQ", Type: "unique_id", Extra: "REQ"},
				{Name: "Plain English", Type: "rich_text"},
				{Name: "Precise statement", Type: "rich_text"},
				{Name: "Source", Type: "select", Options: list("Interview", "Meeting", "Product", "Customer", "Regulation", "Engineering", "Backlog")},
				{Name: "Provenance", Type: "rich_text"},
				{Name: "Bounded context", Type: "multi_select", Options: bc("Spans contexts")},
				{Name: "Status", Type: "select", Options: list("Proposed", "Agreed", "Deferred", "Dropped", "Superseded")},
				{Name: "Built", Type: "select", Options: list("Not built", "Partly", "Built")},
				{Name: "Decisions", Type: "relation"},
				{Name: "Glossary terms", Type: "relation"},
				{Name: "Questions", Type: "relation"},
				{Name: "Open questions", Type: "rollup"},
				{Name: "Linear tickets", Type: "rich_text"},
				{Name: "Created", Type: "created_time"},
			}},
			"findings": {Title: "Findings", Properties: []Property{
				{Name: "Finding", Type: "title"},
				{Name: "FND", Type: "unique_id", Extra: "FND"},
				{Name: "Evidence", Type: "rich_text"},
				{Name: "Source", Type: "rich_text"},
				{Name: "Checked on", Type: "date"},
				{Name: "Status", Type: "select", Options: list("Observed", "Inferred", "Confirmed", "Overturned")},
				{Name: "Bounded context", Type: "multi_select", Options: bc("Spans contexts")},
				{Name: "Glossary terms", Type: "relation", Extra: "glossary"},
				{Name: "Decisions", Type: "relation", Extra: "decisions"},
				{Name: "Open questions", Type: "relation", Extra: "openQuestions"},
				{Name: "Corrects", Type: "relation", Extra: "findings"},
				{Name: "Corrected by", Type: "relation", Extra: "findings"},
				{Name: "Found by", Type: "rich_text"},
				{Name: "Created", Type: "created_time"},
			}},
		},
		Rows: map[string][]Fields{
			"glossary": {
				{"Term": "Product", "Kind": "Term", "Bounded context": "Catalog", "Status": "Agreed", "Definition": "Something the shop sells, with a name, a price and a stock level.", "Refers to": list("Stock level")},
				{"Term": "Stock level", "Kind": "Term", "Bounded context": "Catalog", "Status": "Agreed", "Definition": "How many of a product the shop can sell right now.", "Refers to": list("Product")},
				{"Term": "Basket", "Kind": "Term", "Bounded context": "Ordering", "Status": "Deprecated", "Definition": "Old word for the products a customer has picked."},
				{"Term": "Cart", "Kind": "Term", "Bounded context": "Ordering", "Status": "Agreed", "Replaces": list("Basket"), "Avoid": "trolley", "Definition": "The products a customer has picked but not yet ordered.", "Refers to": list("Product", "Customer", "Order")},
				{"Term": "Order", "Kind": "Term", "Bounded context": "Ordering", "Status": "Agreed", "Definition": "A customer's request to buy one or more products, made at checkout.", "Refers to": list("Customer", "Product")},
				{"Term": "Order line", "Kind": "Term", "Bounded context": "Ordering", "Status": "Agreed", "Avoid": "item, line item", "Definition": "One product and its quantity within an order.", "Refers to": list("Product", "Order")},
				{"Term": "Order Placed", "Kind": "Event", "Bounded context": "Ordering", "Status": "Agreed", "Definition": "Recorded when a customer confirms checkout and the order exists.", "About": list("Order")},
				{"Term": "Order Cancelled", "Kind": "Event", "Bounded context": "Ordering", "Status": "Proposed", "Definition": "Recorded when an order is cancelled before it ships.", "About": list("Order")},
				{"Term": "Payment", "Kind": "Term", "Bounded context": "Payments", "Status": "Agreed", "Definition": "Money a customer pays for an order.", "Refers to": list("Money", "Customer", "Order")},
				{"Term": "Payment Captured", "Kind": "Event", "Bounded context": "Payments", "Status": "Agreed", "Definition": "Recorded when the money is taken from the customer's card.", "About": list("Payment")},
				{"Term": "Refund", "Kind": "Term", "Bounded context": "Payments", "Status": "Proposed", "Definition": "Money returned to a customer for all or part of an order.", "Refers to": list("Money", "Customer", "Order")},
				{"Term": "Shipment", "Kind": "Term", "Bounded context": "Shipping", "Status": "Agreed", "Definition": "A parcel that leaves the warehouse with some or all of an order's lines.", "Refers to": list("Order", "Order line")},
				{"Term": "Order Shipped", "Kind": "Event", "Bounded context": "Shipping", "Status": "Agreed", "Definition": "Recorded when the first shipment for an order leaves the warehouse.", "About": list("Order", "Shipment")},
				{"Term": "Money", "Kind": "Term", "Bounded context": "Spans contexts", "Status": "Agreed", "Definition": "An amount in one currency, the same in every part of the shop."},
				{"Term": "Customer", "Kind": "Role", "Bounded context": "Outside the system", "Status": "Agreed", "Definition": "A person who buys from the shop."},
				{"Term": "Picker", "Kind": "Role", "Bounded context": "Outside the system", "Status": "Proposed", "Definition": "A warehouse worker who collects an order's products from the shelves.", "Refers to": list("Order", "Product")},
			},
			"decisions": {
				{"Decision": "Orders can't change once placed", "Status": "Accepted", "Built": "Built", "Bounded context": list("Ordering"), "Summary": "An Order is fixed after Order Placed; changes are a cancellation and a new order."},
				{"Decision": "Rename Basket to Cart", "Status": "Accepted", "Built": "Built", "Bounded context": list("Ordering"), "Summary": "The glossary and code say Cart; Basket is Deprecated."},
				{"Decision": "Payments listens for Order Placed instead of reading order tables", "Status": "Accepted", "Built": "Partly", "Bounded context": list("Payments", "Ordering"), "Summary": "Payments starts work on the Order Placed event; it never reads Ordering tables."},
				{"Decision": "Capture payment when the order ships", "Status": "Accepted", "Built": "Not built", "Bounded context": list("Payments", "Shipping"), "Summary": "Payment Captured happens on Order Shipped, not at checkout."},
				{"Decision": "Cancelling an order refunds it through Payments", "Status": "Proposed", "Built": "Not built", "Bounded context": list("Ordering", "Payments"), "Summary": "Order Cancelled triggers a Refund in Payments; Ordering never moves money."},
				{"Decision": "Hold stock for 30 minutes at checkout", "Status": "Proposed", "Built": "Not built", "Bounded context": list("Catalog", "Ordering"), "Summary": "Checkout reserves Stock level for 30 minutes, then releases it."},
				{"Decision": "One shipment per warehouse", "Status": "Superseded", "Built": "Built", "Bounded context": list("Shipping"), "Summary": "Each warehouse sends one Shipment per Order."},
				{"Decision": "Allow split shipments from one warehouse", "Status": "Accepted", "Built": "Partly", "Bounded context": list("Shipping"), "Summary": "A warehouse can send in-stock lines now and the rest later as further Shipments."},
				{"Decision": "Store money as whole minor units", "Status": "Accepted", "Built": "Built", "Bounded context": list("Spans contexts"), "Summary": "Amounts are integers in the currency minor unit (cents), never floats."},
			},
			"openQuestions": {
				{"Question": "Can a customer cancel an order after part of it has shipped?", "Status": "Open", "Bounded context": list("Ordering", "Shipping")},
				{"Question": "Who approves refunds above the automatic limit?", "Status": "Open", "Bounded context": list("Payments")},
				{"Question": "Does a price change affect products already in a cart?", "Status": "Answered", "Bounded context": list("Catalog", "Ordering"), "Answer": "No: a cart keeps the price shown when the product was added."},
				{"Question": "Is Shipping a separate bounded context from Ordering?", "Status": "Open", "Bounded context": list("Shipping")},
			},
			"requirements": {
				{"Requirement": "Customer places an order from a cart", "Status": "Agreed", "Built": "Built", "Bounded context": list("Ordering")},
				{"Requirement": "Customer cancels an order before it ships", "Status": "Agreed", "Built": "Not built", "Bounded context": list("Ordering")},
				{"Requirement": "Refund a cancelled order automatically", "Status": "Proposed", "Built": "Not built", "Bounded context": list("Payments")},
				{"Requirement": "Customer sees each shipment's tracking link", "Status": "Proposed", "Built": "Partly", "Bounded context": list("Shipping")},
				{"Requirement": "Hold stock for a customer during checkout", "Status": "Deferred", "Bounded context": list("Catalog")},
			},
			"findings": {
				{"Finding": "Most orders leave in one shipment: 912 of 1,000 in October", "Status": "Observed", "Bounded context": list("Shipping"), "Checked on": "2026-11-12", "Evidence": "912 one shipment, 71 two, 17 three or more.", "Source": "Warehouse export, shipments table, October", "Found by": "Engineering", "Glossary terms": list("Shipment", "Order"), "Decisions": list("Allow split shipments from one warehouse")},
				{"Finding": "The old shop stores a refund as a negative payment", "Status": "Overturned", "Bounded context": list("Payments"), "Checked on": "2026-10-02", "Evidence": "Read from a sample of the payments.amount column.", "Source": "Old shop database, payments.amount", "Glossary terms": list("Refund"), "Corrected by": list("Refunds sit in their own table in the old shop, linked to the payment")},
				{"Finding": "Refunds sit in their own table in the old shop, linked to the payment", "Status": "Confirmed", "Bounded context": list("Payments"), "Checked on": "2026-11-03", "Evidence": "refunds.payment_id points at payments.id; 0 negative amounts in payments.", "Source": "Old shop database, refunds table", "Glossary terms": list("Refund", "Payment"), "Corrects": list("The old shop stores a refund as a negative payment"), "Open questions": list("Who approves refunds above the automatic limit?")},
				{"Finding": "Carts are left unordered after about a day: median 26 hours", "Status": "Inferred", "Bounded context": list("Ordering"), "Checked on": "2026-11-18", "Evidence": "Median time from a cart's last change to its expiry in the old shop.", "Source": "Old shop database, carts.updated_at", "Glossary terms": list("Cart")},
			},
		},
	}
}
