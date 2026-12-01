// Package mocknotion is a small stand-in for the parts of the Notion API
// (version 2026-03-11) that the domain index uses: retrieve a data source, query
// a data source, and GET /users/me. For tests and offline demos only.
//
// Helpers over HTTP, for trying the index by hand (not part of Notion's API):
//
//	POST /__edit   {"db":"glossary","title":"Refund","set":{"Status":"Agreed"}}  edit or add a row
//	POST /__delay  {"ms":5000}                                                  slow every response
//	GET  /__log                                                                 requests seen so far
package mocknotion

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const Token = "mock-token"

var colors = []string{"blue", "green", "purple", "orange", "pink", "brown", "red", "yellow", "gray"}

// Request is one call the mock saw.
type Request struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Query   string `json:"query"`
	Version string `json:"version"`
}

type page struct {
	id     string
	uid    int
	fields Fields
	edited time.Time
}

type Mock struct {
	// PageSize caps how many rows one query returns, to exercise paging. 0 means 100.
	PageSize int

	mu       sync.Mutex
	fixture  *Fixture
	pages    map[string][]*page
	counters map[string]int
	delay    time.Duration
	log      []Request
	clock    time.Time
	server   *http.Server
}

// New makes a mock holding the fixture's databases and rows.
func New(fixture *Fixture) *Mock {
	m := &Mock{fixture: fixture, pages: map[string][]*page{}, counters: map[string]int{}}
	m.clock = time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	for _, db := range Databases {
		for _, fields := range fixture.Rows[db] {
			m.addRow(db, fields)
		}
	}
	// The full index runs "now"; rows were last edited before it.
	m.clock = time.Now().Add(-10 * time.Minute)
	return m
}

func uuid() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (m *Mock) addRow(db string, fields Fields) *page {
	m.counters[db]++
	m.clock = m.clock.Add(time.Minute)
	p := &page{id: uuid(), uid: m.counters[db], fields: Fields{}, edited: m.clock}
	for k, v := range fields {
		p.fields[k] = v
	}
	m.pages[db] = append(m.pages[db], p)
	return p
}

func (m *Mock) titleProperty(db string) string { return m.fixture.Schemas[db].Properties[0].Name }

func (m *Mock) find(db, title string) *page {
	if m.fixture.Schemas[db] == nil {
		return nil
	}
	name := m.titleProperty(db)
	for _, p := range m.pages[db] {
		if p.fields[name] == title {
			return p
		}
	}
	return nil
}

// Edit changes the row with that title, or adds it, and marks it edited now.
func (m *Mock) Edit(db, title string, set Fields) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.find(db, title)
	if p == nil {
		p = m.addRow(db, Fields{m.titleProperty(db): title})
	}
	for k, v := range set {
		p.fields[k] = v
	}
	p.edited = time.Now()
}

// Set changes a row's fields without marking it edited, as if it had always been so.
func (m *Mock) Set(db, title string, set Fields) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p := m.find(db, title); p != nil {
		for k, v := range set {
			p.fields[k] = v
		}
	}
}

// SetDelay slows every response from now on.
func (m *Mock) SetDelay(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.delay = d
}

// Log gives the API requests seen so far.
func (m *Mock) Log() []Request {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Request{}, m.log...)
}

// Listen starts serving on addr ("127.0.0.1:0" for any free port) and gives the
// base URL to use as DOMAIN_NOTION_API_BASE.
func (m *Mock) Listen(addr string) (string, error) {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	m.server = &http.Server{Handler: m}
	go func() { _ = m.server.Serve(l) }()
	return "http://" + l.Addr().String() + "/v1", nil
}

func (m *Mock) Close() {
	if m.server != nil {
		_ = m.server.Close()
	}
}

// ---------------------------------------------------------------- shapes

// An object whose keys keep their order, as Notion's properties do.
type ordered []member

type member struct {
	key   string
	value any
}

func (o ordered) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, kv := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := json.Marshal(kv.key)
		value, err := json.Marshal(kv.value)
		if err != nil {
			return nil, err
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

type object = map[string]any

// Real property IDs are short strings such as ":uK[", sent URL-encoded as "%3AuK%5B".
func propertyID(i int, p Property) string {
	if p.Type == "title" {
		return "title"
	}
	return fmt.Sprintf("%d:%s[", i, p.Name[:min(3, len(p.Name))])
}

func (m *Mock) schema(db string) object {
	def := m.fixture.Schemas[db]
	properties := ordered{}
	for i, p := range def.Properties {
		prop := object{"id": url.QueryEscape(propertyID(i, p)), "name": p.Name, "type": p.Type, "description": nil}
		switch p.Type {
		case "select", "multi_select", "status":
			options := []object{}
			for j, name := range p.Options {
				options = append(options, object{"id": strconv.Itoa(j), "name": name, "color": colors[j%len(colors)]})
			}
			prop[p.Type] = object{"options": options}
		case "unique_id":
			prop["unique_id"] = object{"prefix": p.Extra}
		case "relation":
			prop["relation"] = object{}
			if p.Extra != "" {
				prop["relation"] = object{"data_source_id": DataSourceIDs[p.Extra]}
			}
		default:
			prop[p.Type] = object{}
		}
		properties = append(properties, member{p.Name, prop})
	}
	return object{
		"object":     "data_source",
		"id":         DataSourceIDs[db],
		"title":      []object{{"type": "text", "plain_text": def.Title}},
		"properties": properties,
	}
}

func text(s string) []object {
	if s == "" {
		return []object{}
	}
	return []object{{"type": "text", "plain_text": s, "text": object{"content": s}}}
}

func asList(v any) []string {
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		var out []string
		for _, s := range l {
			out = append(out, fmt.Sprint(s))
		}
		return out
	}
	return nil
}

func asText(v any) string {
	s, _ := v.(string)
	return s
}

func (m *Mock) value(p Property, pg *page) object {
	v := pg.fields[p.Name]
	named := func() any {
		if s := asText(v); s != "" {
			return object{"name": s}
		}
		return nil
	}
	switch p.Type {
	case "title":
		title := text(asText(v))
		if len(title) == 0 {
			title = []object{{"type": "text", "plain_text": "", "text": object{"content": ""}}}
		}
		return object{"title": title}
	case "rich_text":
		return object{"rich_text": text(asText(v))}
	case "select":
		return object{"select": named()}
	case "status":
		return object{"status": named()}
	case "multi_select":
		options := []object{}
		for _, name := range asList(v) {
			options = append(options, object{"name": name})
		}
		return object{"multi_select": options}
	case "unique_id":
		return object{"unique_id": object{"prefix": p.Extra, "number": pg.uid}}
	case "relation":
		links := []object{}
		for _, title := range asList(v) {
			if other := m.find(p.Extra, title); other != nil {
				links = append(links, object{"id": other.id})
			}
		}
		return object{"relation": links, "has_more": false}
	case "date":
		if day := asText(v); day != "" {
			return object{"date": object{"start": day, "end": nil, "time_zone": nil}}
		}
		return object{"date": nil}
	}
	return object{p.Type: nil}
}

const isoMillis = "2006-01-02T15:04:05.000Z"

func (m *Mock) toPage(db string, pg *page, only map[string]bool) object {
	properties := object{}
	for i, p := range m.fixture.Schemas[db].Properties {
		id := propertyID(i, p)
		if only != nil && !only[id] {
			continue
		}
		prop := m.value(p, pg)
		prop["id"] = url.QueryEscape(id)
		prop["type"] = p.Type
		properties[p.Name] = prop
	}
	return object{"object": "page", "id": pg.id, "last_edited_time": pg.edited.UTC().Format(isoMillis), "in_trash": false, "properties": properties}
}

func matches(pg *page, filter object) (bool, error) {
	if filter == nil {
		return true, nil
	}
	each := func(key string, all bool) (bool, error) {
		list, _ := filter[key].([]any)
		for _, f := range list {
			sub, _ := f.(object)
			ok, err := matches(pg, sub)
			if err != nil {
				return false, err
			}
			if ok != all {
				return ok, nil
			}
		}
		return all, nil
	}
	if _, ok := filter["or"]; ok {
		return each("or", false)
	}
	if _, ok := filter["and"]; ok {
		return each("and", true)
	}
	if filter["timestamp"] == "last_edited_time" {
		cond, _ := filter["last_edited_time"].(object)
		since, err := time.Parse(time.RFC3339Nano, asText(cond["on_or_after"]))
		if err != nil {
			return false, err
		}
		return !pg.edited.Before(since), nil
	}
	v := pg.fields[asText(filter["property"])]
	for _, kind := range []string{"status", "select"} {
		if cond, ok := filter[kind].(object); ok {
			return asText(v) == asText(cond["equals"]), nil
		}
	}
	if cond, ok := filter["multi_select"].(object); ok {
		for _, name := range asList(v) {
			if name == asText(cond["contains"]) {
				return true, nil
			}
		}
		return false, nil
	}
	return false, fmt.Errorf("mock can't filter %v", filter)
}

// ---------------------------------------------------------------- server

var dataSourcePath = regexp.MustCompile(`^/v1/data_sources/([^/]+)(/query)?$`)

func dbFor(id string) string {
	for _, db := range Databases {
		if strings.ReplaceAll(DataSourceIDs[db], "-", "") == strings.ReplaceAll(id, "-", "") {
			return db
		}
	}
	return ""
}

func notionError(status int, code, message string) (int, any) {
	return status, object{"object": "error", "status": status, "code": code, "message": message}
}

func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	var body object
	_ = json.Unmarshal(data, &body)

	m.mu.Lock()
	status, reply := m.answer(r, body)
	delay := m.delay
	m.mu.Unlock()

	select {
	case <-r.Context().Done():
		return
	case <-time.After(delay):
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(reply)
}

// answer is called with the lock held.
func (m *Mock) answer(r *http.Request, body object) (int, any) {
	ok := object{"ok": true}
	switch r.URL.Path {
	case "/__edit":
		db, title := asText(body["db"]), asText(body["title"])
		if m.fixture.Schemas[db] == nil {
			return notionError(400, "invalid_request", "No such database.")
		}
		p := m.find(db, title)
		if p == nil {
			p = m.addRow(db, Fields{m.titleProperty(db): title})
		}
		set, _ := body["set"].(object)
		for k, v := range set {
			p.fields[k] = v
		}
		p.edited = time.Now()
		return 200, ok
	case "/__delay":
		ms, _ := body["ms"].(float64)
		m.delay = time.Duration(ms * float64(time.Millisecond))
		return 200, ok
	case "/__log":
		return 200, append([]Request{}, m.log...)
	}
	query := ""
	if r.URL.RawQuery != "" {
		query = "?" + r.URL.RawQuery
	}
	m.log = append(m.log, Request{r.Method, r.URL.Path, query, r.Header.Get("Notion-Version")})
	if r.Header.Get("Authorization") != "Bearer "+Token {
		return notionError(401, "unauthorized", "API token is invalid.")
	}
	if r.Method == http.MethodGet && r.URL.Path == "/v1/users/me" {
		return 200, object{"object": "user", "id": uuid(), "type": "bot", "name": "Domain index (mock)"}
	}
	match := dataSourcePath.FindStringSubmatch(r.URL.Path)
	db := ""
	if match != nil {
		db = dbFor(match[1])
	}
	if db == "" {
		return notionError(404, "object_not_found", "Could not find data source.")
	}
	if r.Method == http.MethodGet && match[2] == "" {
		return 200, m.schema(db)
	}
	if r.Method != http.MethodPost || match[2] == "" {
		return notionError(400, "invalid_request", "Unsupported.")
	}
	var only map[string]bool
	if ids := r.URL.Query()["filter_properties"]; len(ids) > 0 {
		only = map[string]bool{}
		for _, id := range ids {
			only[id] = true
		}
	}
	filter, _ := body["filter"].(object)
	var all []*page
	for _, p := range m.pages[db] {
		matched, err := matches(p, filter)
		if err != nil {
			return notionError(400, "validation_error", err.Error())
		}
		if matched {
			all = append(all, p)
		}
	}
	size := 100
	if n, ok := body["page_size"].(float64); ok && n > 0 {
		size = int(n)
	}
	if m.PageSize > 0 {
		size = min(size, m.PageSize)
	}
	start, _ := strconv.Atoi(asText(body["start_cursor"]))
	end := min(start+size, len(all))
	results := []object{}
	for _, p := range all[min(start, len(all)):end] {
		results = append(results, m.toPage(db, p, only))
	}
	var next any
	if end < len(all) {
		next = strconv.Itoa(end)
	}
	return 200, object{"object": "list", "results": results, "has_more": end < len(all), "next_cursor": next}
}
