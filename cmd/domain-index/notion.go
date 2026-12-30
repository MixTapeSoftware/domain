package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
)

// unavailable is a failure worth one line in the session: Notion can't be
// reached, is slow, or refused the request.
type unavailable struct{ msg string }

func (e *unavailable) Error() string { return e.msg }

func isUnavailable(err error) bool {
	var u *unavailable
	return errors.As(err, &u)
}

// ------------------------------------------------------------------ HTTP

// Only requests to Notion over HTTPS go through HTTPS_PROXY, and NO_PROXY is honoured.
func proxyFor(req *http.Request) (*url.URL, error) {
	if req.URL.Scheme != "https" {
		return nil, nil
	}
	return http.ProxyFromEnvironment(req)
}

func proxyForBase(apiBase string) *url.URL {
	req, err := http.NewRequest(http.MethodGet, apiBase, nil)
	if err != nil {
		return nil
	}
	p, _ := proxyFor(req)
	return p
}

type notionClient struct {
	token, base, tokenEnv string
	ctx                   context.Context
	cancel                context.CancelFunc
	timeoutMessage        string
	started               time.Time
	requests              atomic.Int32
	http                  *http.Client
}

func formatNumber(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// One deadline covers every request the client makes.
func newNotion(token string, cfg *config, timeoutMs float64) *notionClient {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = proxyFor
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(math.Max(1, timeoutMs)*float64(time.Millisecond)))
	return &notionClient{
		token:          token,
		base:           cfg.APIBase,
		tokenEnv:       cfg.TokenEnv,
		ctx:            ctx,
		cancel:         cancel,
		timeoutMessage: fmt.Sprintf("Notion didn't answer within %s s", formatNumber(math.Round(timeoutMs/100)/10)),
		started:        time.Now(),
		http: &http.Client{
			Transport: transport,
			// Notion's API doesn't redirect; don't carry the token anywhere else.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func describeHTTPError(status int, message, tokenEnv string) string {
	detail := ""
	if message != "" {
		detail = ": " + message
	}
	switch status {
	case 401:
		return fmt.Sprintf("Notion rejected the token in $%s (401)", tokenEnv)
	case 403:
		return "the integration lacks access (403)" + detail
	case 404:
		return "a database isn't shared with the integration (404)" + detail
	case 429:
		return "Notion is rate limiting requests (429)"
	}
	return fmt.Sprintf("Notion returned %d%s", status, detail)
}

func (n *notionClient) call(method, pathname string, body, out any) error {
	if n.ctx.Err() != nil {
		return &unavailable{n.timeoutMessage}
	}
	n.requests.Add(1)
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(n.ctx, method, n.base+pathname, payload)
	if err != nil {
		return &unavailable{"Notion is unreachable (the API address isn't a URL)"}
	}
	req.Header.Set("Authorization", "Bearer "+n.token)
	req.Header.Set("Notion-Version", notionVersion)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	fail := func(err error) error {
		if n.ctx.Err() != nil {
			return &unavailable{n.timeoutMessage}
		}
		return &unavailable{fmt.Sprintf("Notion is unreachable (%s)", errCode(err))}
	}
	res, err := n.http.Do(req)
	if err != nil {
		return fail(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return fail(err)
	}
	if res.StatusCode >= 400 {
		var problem struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(data, &problem)
		return &unavailable{describeHTTPError(res.StatusCode, oneLine(problem.Message), n.tokenEnv)}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return errors.New("Notion's reply wasn't the JSON expected")
	}
	return nil
}

func (n *notionClient) get(pathname string, out any) error {
	return n.call(http.MethodGet, pathname, nil, out)
}

func (n *notionClient) post(pathname string, body, out any) error {
	return n.call(http.MethodPost, pathname, body, out)
}

// parallel runs fn for 0..n-1 at once and gives the first failure, if any.
func parallel(n int, fn func(i int) error) error {
	errs := make(chan error, n)
	for i := range n {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					errs <- fmt.Errorf("%v", r)
				}
			}()
			errs <- fn(i)
		}()
	}
	for range n {
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------- Notion

// The whitespace a line of the index may be broken by, and the characters that break it.
func isSpace(r rune) bool { return unicode.IsSpace(r) || r == 0xFEFF }

func isBreak(r rune) bool {
	switch r {
	case '\r', '\n', '\v', '\f', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// Text from Notion goes into the session's context. A line break in a row would let
// it start what looks like the index's own heading or instruction, so every value
// from Notion is kept on one line.
func oneLine(s string) string {
	if !strings.ContainsFunc(s, isBreak) {
		return s
	}
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); {
		if !isSpace(runes[i]) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		j, broken := i, false
		for j < len(runes) && isSpace(runes[j]) {
			broken = broken || isBreak(runes[j])
			j++
		}
		if broken {
			b.WriteByte(' ')
		} else {
			b.WriteString(string(runes[i:j]))
		}
		i = j
	}
	return b.String()
}

type richText struct {
	PlainText *string `json:"plain_text"`
	Text      *struct {
		Content *string `json:"content"`
	} `json:"text"`
}

func plain(rich []richText) string {
	var b strings.Builder
	for _, t := range rich {
		if t.PlainText != nil {
			b.WriteString(*t.PlainText)
		} else if t.Text != nil && t.Text.Content != nil {
			b.WriteString(*t.Text.Content)
		}
	}
	return oneLine(b.String())
}

type option struct {
	Name *string `json:"name"`
}

func optionNames(options []option) []string {
	names := []string{}
	for _, o := range options {
		if o.Name != nil {
			names = append(names, oneLine(*o.Name))
		}
	}
	return names
}

// A property's value: text, a list (of option names or page IDs), or nothing.
type value struct {
	text   string
	list   []string
	isText bool
	isList bool
}

func (v value) str() string { return strings.TrimSpace(v.text) }

func propertyValue(raw json.RawMessage) value {
	var p struct {
		Type        string     `json:"type"`
		Title       []richText `json:"title"`
		RichText    []richText `json:"rich_text"`
		Select      *option    `json:"select"`
		Status      *option    `json:"status"`
		MultiSelect []option   `json:"multi_select"`
		Relation    []struct {
			ID string `json:"id"`
		} `json:"relation"`
		UniqueID *struct {
			Prefix *string  `json:"prefix"`
			Number *float64 `json:"number"`
		} `json:"unique_id"`
		Date *struct {
			Start *string `json:"start"`
		} `json:"date"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &p) != nil {
		return value{}
	}
	one := func(o *option) value {
		if o == nil || o.Name == nil {
			return value{}
		}
		return value{text: oneLine(*o.Name), isText: true}
	}
	switch p.Type {
	case "title":
		return value{text: plain(p.Title), isText: true}
	case "rich_text":
		return value{text: plain(p.RichText), isText: true}
	case "select":
		return one(p.Select)
	case "status":
		return one(p.Status)
	case "multi_select":
		return value{list: optionNames(p.MultiSelect), isList: true}
	case "relation":
		ids := []string{}
		for _, r := range p.Relation {
			if id := normalizeID(r.ID); id != "" {
				ids = append(ids, id)
			}
		}
		return value{list: ids, isList: true}
	case "unique_id":
		if p.UniqueID == nil || p.UniqueID.Number == nil {
			return value{}
		}
		number := formatNumber(*p.UniqueID.Number)
		if p.UniqueID.Prefix != nil && *p.UniqueID.Prefix != "" {
			return value{text: oneLine(*p.UniqueID.Prefix) + "-" + number, isText: true}
		}
		return value{text: number, isText: true}
	case "date":
		// The day only: a finding says when it was checked, not the hour.
		if p.Date == nil || p.Date.Start == nil {
			return value{}
		}
		return value{text: firstRunes(oneLine(*p.Date.Start), 10), isText: true}
	}
	return value{}
}

type propRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type schema struct {
	DB            string              `json:"db"`
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	Columns       []string            `json:"columns"`
	Props         map[string]*propRef `json:"props"`
	BcOptions     []string            `json:"bcOptions"`
	StatusOptions []string            `json:"statusOptions"`
	Missing       []string            `json:"missing"`
	Outdated      []string            `json:"outdated"`
}

type dataSource struct {
	ID         string        `json:"id"`
	Title      []richText    `json:"title"`
	Properties orderedObject `json:"properties"`
}

type dsProperty struct {
	propRef
	options []string
}

func parseSchema(db string, ds *dataSource) *schema {
	var props []dsProperty
	for _, key := range ds.Properties.keys {
		var fields map[string]json.RawMessage
		if json.Unmarshal(ds.Properties.values[key], &fields) != nil {
			continue
		}
		var p dsProperty
		_ = json.Unmarshal(fields["id"], &p.ID)
		_ = json.Unmarshal(fields["name"], &p.Name)
		_ = json.Unmarshal(fields["type"], &p.Type)
		var settings struct {
			Options []option `json:"options"`
		}
		_ = json.Unmarshal(fields[p.Type], &settings)
		p.options = optionNames(settings.Options)
		props = append(props, p)
	}
	byName := func(name string) *dsProperty {
		for i := range props {
			if props[i].Name == name {
				return &props[i]
			}
		}
		for i := range props {
			if sameFold(props[i].Name, name) {
				return &props[i]
			}
		}
		return nil
	}
	byType := func(kind string) *dsProperty {
		for i := range props {
			if props[i].Type == kind {
				return &props[i]
			}
		}
		return nil
	}
	pick := func(p *dsProperty) *propRef {
		if p == nil {
			return nil
		}
		ref := p.propRef
		return &ref
	}
	options := func(p *dsProperty) []string {
		if p == nil {
			return []string{}
		}
		return p.options
	}
	title := byType("title")
	s := &schema{
		DB:      db,
		ID:      normalizeID(ds.ID),
		Name:    plain(ds.Title),
		Columns: []string{},
		Props:   map[string]*propRef{"title": pick(title), "uid": pick(byType("unique_id"))},
	}
	if s.Name == "" {
		s.Name = labels[db]
	}
	if title != nil {
		s.Columns = append(s.Columns, oneLine(title.Name))
	}
	for i := range props {
		if &props[i] != title {
			s.Columns = append(s.Columns, oneLine(props[i].Name))
		}
	}
	for _, key := range columnKeys {
		if only := columnOnlyIn[key]; only != "" && only != db {
			continue
		}
		s.Props[key] = pick(byName(columnNames[key]))
	}
	s.BcOptions = options(byName(columnNames["bc"]))
	s.StatusOptions = options(byName(columnNames["status"]))
	s.Missing = []string{}
	for _, key := range required[db] {
		if s.Props[key] != nil {
			continue
		}
		switch key {
		case "title":
			s.Missing = append(s.Missing, "a title column")
		case "uid":
			s.Missing = append(s.Missing, "a unique ID column")
		default:
			s.Missing = append(s.Missing, `"`+columnNames[key]+`"`)
		}
	}
	s.Outdated = []string{}
	if db == "glossary" {
		var absent []string
		for _, name := range laterGlossaryColumns {
			if byName(name) == nil {
				absent = append(absent, `"`+name+`"`)
			}
		}
		if len(absent) > 0 {
			s.Outdated = append(s.Outdated, "no "+strings.Join(absent, ", "))
		}
		if r := s.Props["replaces"]; r != nil && r.Type != "relation" {
			s.Outdated = append(s.Outdated, `"Replaces" is text, not a link to the old row`)
		}
	}
	return s
}

// A row of any of the databases, with only what the index and the mirror read.
type row struct {
	ID     string   `json:"id"`
	DB     string   `json:"db,omitempty"`
	Title  string   `json:"title"`
	UID    string   `json:"uid,omitempty"`
	Status string   `json:"status,omitempty"`
	Built  string   `json:"built,omitempty"`
	Bcs    []string `json:"bcs"`
	Kind   string   `json:"kind,omitempty"`
	Def    string   `json:"def,omitempty"`
	// Replaces links to the old row; a Glossary from an older setup has it as
	// text naming the old word.
	Replaces     []string `json:"replaces,omitempty"`
	ReplacesText string   `json:"replacesText,omitempty"`
	About        []string `json:"about,omitempty"`
	Avoid        string   `json:"avoid,omitempty"`
	Refers       []string `json:"refers,omitempty"`
	Summary      string   `json:"summary,omitempty"`
	// A finding's own columns; Terms links the glossary rows it bears on.
	Evidence string   `json:"evidence,omitempty"`
	Source   string   `json:"source,omitempty"`
	Checked  string   `json:"checked,omitempty"`
	Terms    []string `json:"terms,omitempty"`
	Edited   string   `json:"edited,omitempty"`
}

type page struct {
	Object         string                     `json:"object"`
	ID             string                     `json:"id"`
	LastEditedTime string                     `json:"last_edited_time"`
	Properties     map[string]json.RawMessage `json:"properties"`
}

func toRow(s *schema, p *page) *row {
	get := func(key string) value {
		ref := s.Props[key]
		if ref == nil {
			return value{}
		}
		return propertyValue(p.Properties[ref.Name])
	}
	r := &row{
		ID:       strings.ReplaceAll(p.ID, "-", ""),
		Title:    get("title").str(),
		UID:      get("uid").text,
		Status:   get("status").text,
		Built:    get("built").text,
		Bcs:      []string{},
		Kind:     get("kind").text,
		Def:      get("def").str(),
		About:    get("about").list,
		Avoid:    get("avoid").str(),
		Refers:   get("refers").list,
		Summary:  get("summary").str(),
		Evidence: get("evidence").str(),
		Source:   get("source").str(),
		Checked:  get("checked").text,
		Terms:    get("terms").list,
		Edited:   p.LastEditedTime,
	}
	if r.Title == "" {
		r.Title = "(untitled)"
	}
	if bc := get("bc"); bc.isList {
		r.Bcs = bc.list
	} else if bc.text != "" {
		r.Bcs = []string{bc.text}
	}
	if replaces := get("replaces"); replaces.isList {
		r.Replaces = replaces.list
	} else {
		r.ReplacesText = replaces.str()
	}
	return r
}

func loadSchemas(n *notionClient, cfg *config, dbs []string) (map[string]*schema, error) {
	found := make([]*schema, len(dbs))
	err := parallel(len(dbs), func(i int) error {
		var ds dataSource
		if err := n.get("/data_sources/"+cfg.DataSources[dbs[i]], &ds); err != nil {
			return err
		}
		found[i] = parseSchema(dbs[i], &ds)
		return nil
	})
	if err != nil {
		return nil, err
	}
	schemas := map[string]*schema{}
	for i, db := range dbs {
		schemas[db] = found[i]
	}
	return schemas, nil
}

type filter = map[string]any

func queryRows(n *notionClient, s *schema, where filter) ([]*row, error) {
	// Property IDs come back URL-encoded already, so they go into the query string as they are.
	var wanted []string
	for _, key := range propKeys {
		if ref := s.Props[key]; ref != nil {
			wanted = append(wanted, "filter_properties="+ref.ID)
		}
	}
	pathname := "/data_sources/" + s.ID + "/query"
	if len(wanted) > 0 {
		pathname += "?" + strings.Join(wanted, "&")
	}
	rows := []*row{}
	cursor := ""
	for {
		body := map[string]any{"page_size": 100}
		if where != nil {
			body["filter"] = where
		}
		if cursor != "" {
			body["start_cursor"] = cursor
		}
		var res struct {
			Results    []page  `json:"results"`
			HasMore    bool    `json:"has_more"`
			NextCursor *string `json:"next_cursor"`
		}
		if err := n.post(pathname, body, &res); err != nil {
			return nil, err
		}
		for i := range res.Results {
			if res.Results[i].Object == "page" {
				rows = append(rows, toRow(s, &res.Results[i]))
			}
		}
		if !res.HasMore || res.NextCursor == nil || *res.NextCursor == "" {
			return rows, nil
		}
		cursor = *res.NextCursor
	}
}

func statusFilter(s *schema, status string) filter {
	p := s.Props["status"]
	if p == nil {
		return nil
	}
	return filter{"property": p.Name, p.Type: filter{"equals": status}}
}

// loadRows reads only the Open questions, when the database has a Status; a row it
// would leave out has no place in the mirror either.
func leftOutOfLoad(schemas map[string]*schema, kind string, r *row) bool {
	s := schemas[kind]
	return kind == "openQuestions" && s != nil && s.Props["status"] != nil && r.Status != "Open"
}

func editedSince(iso string) filter {
	return filter{"timestamp": "last_edited_time", "last_edited_time": filter{"on_or_after": iso}}
}

func contextsFilter(s *schema, names []string) filter {
	p := s.Props["bc"]
	if p == nil {
		return nil
	}
	op := "equals"
	if p.Type == "multi_select" {
		op = "contains"
	}
	values := append([]string{}, names...)
	if contains(s.BcOptions, spans) && !contains(values, spans) {
		values = append(values, spans)
	}
	any := []filter{}
	for _, v := range values {
		any = append(any, filter{"property": p.Name, p.Type: filter{op: v}})
	}
	return filter{"or": any}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

type rowSet map[string][]*row

// loaded gives the databases that have a schema, in the order of `databases`.
func loaded(schemas map[string]*schema) []string {
	var dbs []string
	for _, db := range databases {
		if schemas[db] != nil {
			dbs = append(dbs, db)
		}
	}
	return dbs
}

func loadRows(n *notionClient, schemas map[string]*schema) (rowSet, error) {
	dbs := loaded(schemas)
	found := make([][]*row, len(dbs))
	err := parallel(len(dbs), func(i int) error {
		var where filter
		if dbs[i] == "openQuestions" {
			where = statusFilter(schemas["openQuestions"], "Open")
		}
		rows, err := queryRows(n, schemas[dbs[i]], where)
		found[i] = rows
		return err
	})
	if err != nil {
		return nil, err
	}
	rows := rowSet{}
	for i, db := range dbs {
		rows[db] = found[i]
	}
	return rows, nil
}

const isoMillis = "2006-01-02T15:04:05.000Z"

func isoTime(t time.Time) string { return t.UTC().Format(isoMillis) }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
