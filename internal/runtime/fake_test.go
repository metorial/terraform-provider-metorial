package runtime_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

type fields = map[string]any

type sent struct {
	method, path string
	query        map[string][]string
	header       http.Header
	raw          string
	body         fields
}

// fakeAPI behaves like the resources in testdata/spec.json need it.
type fakeAPI struct {
	*httptest.Server
	mutex   sync.Mutex
	next    int
	records map[string]fields
	order   []string
	log     []sent
	// intercept answers a request instead of the API if it returns true.
	intercept func(w http.ResponseWriter, request sent) bool
	settings  fields
	pageSize  int
	build     string
	unsettled int
	// flowStatus is what the next version of a part ends with, if not `ready`.
	flowStatus     string
	serverDefaults bool
}

func newFakeAPI(t *testing.T) *fakeAPI {
	api := &fakeAPI{
		records:  map[string]fields{},
		settings: fields{"allow_import": true},
		pageSize: 2,
		build:    "ready",
	}
	api.Server = httptest.NewServer(http.HandlerFunc(api.serve))
	t.Cleanup(api.Close)
	return api
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", "req_test")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (api *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(r.Body)
	request := sent{
		method: r.Method, path: r.URL.Path, query: r.URL.Query(), header: r.Header, raw: string(data), body: fields{},
	}
	if len(data) > 0 && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		decoder := json.NewDecoder(bytes.NewReader(data))
		if err := decoder.Decode(&request.body); err != nil {
			respond(w, 400, fields{"code": "bad_request", "message": err.Error()})
			return
		}
	}

	api.mutex.Lock()
	defer api.mutex.Unlock()
	api.log = append(api.log, request)
	if api.intercept != nil && api.intercept(w, request) {
		return
	}

	status, body := api.handle(request)
	respond(w, status, body)
}

var notFound = fields{"code": "not_found", "message": "The requested thing could not be found."}

func (api *fakeAPI) handle(r sent) (int, any) {
	path := strings.Split(strings.Trim(r.path, "/"), "/")
	if path[0] == "parents" {
		path = path[2:]
	}

	switch path[0] {
	case "providers":
		ids := map[string]string{"github": "pro_1", "pro_1": "pro_1", "linear": "pro_2", "pro_2": "pro_2"}
		if id := ids[path[1]]; id != "" {
			return 200, fields{"id": id}
		}
		return 404, notFound
	case "instance":
		return 200, fields{"id": "ins_1", "project": api.settings}
	case "members":
		items := []any{}
		for _, id := range api.records[r.query["thing_id"][0]]["$members"].([]any) {
			items = append(items, fields{"id": id})
		}
		return 200, api.page(items, r)
	case "builds":
		if len(path) == 1 {
			return 200, fields{"items": []any{fields{"id": "bld_1"}}, "pagination": fields{"has_more_after": false}}
		}
		return 200, fields{"steps": []any{
			fields{"lines": []any{fields{"message": "10%\r50%\rinstalled"}}},
			fields{"lines": []any{fields{"message": "syntax error in index.js"}}},
		}}
	case "versions":
		if r.method == "GET" {
			return 200, fields{"id": path[1], "status": api.build}
		}
		program := api.records[r.body["program_id"].(string)]
		program["draft"] = draftOf(r.body["from"].(fields))
		return 200, fields{"id": "ver_1", "status": "building"}
	case "files":
		api.next++
		return 200, fields{"id": fmt.Sprintf("fil_%d", api.next)}
	case "account-values":
		return 200, fields{"id": "imp_1"}
	}

	prefix := map[string]string{"things": "thg", "access": "acc", "programs": "prg", "hubs": "hub", "accounts": "act", "boxes": "box", "books": "bok"}[path[0]]
	if prefix == "" {
		return 404, fields{"code": "not_found", "message": "No such endpoint: " + r.path}
	}

	if len(path) == 1 && r.method == "GET" {
		items := []any{}
		for _, id := range api.order {
			if record := api.records[id]; record != nil && strings.HasPrefix(id, prefix) {
				items = append(items, present(record))
			}
		}
		return 200, api.page(items, r)
	}

	if len(path) == 1 {
		api.next++
		id := fmt.Sprintf("%s_%d", prefix, api.next)
		record := fields{"id": id}
		api.records[id] = record
		api.order = append(api.order, id)
		api.prepare(path[0], record, r.body)
		return 200, present(record)
	}

	record := api.records[path[1]]
	if record == nil {
		return 404, notFound
	}

	if path[0] == "boxes" && len(path) > 2 {
		record["group"] = r.body["group"]
		return 200, present(record)
	}
	if len(path) > 2 {
		return api.nested(record, path[2:], r)
	}
	switch r.method {
	case "GET":
		return 200, present(record)
	case "PATCH":
		if revision, ok := record["revision"].(int); ok {
			record["revision"] = revision + 1
		}
		merge(record, r.body)
		return 200, present(record)
	default:
		delete(api.records, path[1])
		return 200, fields{"id": path[1]}
	}
}

func (api *fakeAPI) prepare(kind string, record, body fields) {
	switch kind {
	case "things":
		merge(record, fields{
			"status": "active", "owner": fields{"id": "usr_1"}, "level": "low", "size": 10,
			"settings": fields{"a": true, "b": []any{"md"}}, "$members": []any{}, "revision": 1,
			"url": "https://things.example/" + record["id"].(string), "token": "tok_visible",
			"links": []any{fields{"href": "https://a.example"}}, "metadata": fields{}, "tags": []any{},
			"choice": fields{"type": "all"},
		})
		merge(record, body)
	case "access":
		target := body["target"].(fields)
		record["permission"] = "read"
		if target["permission"] != nil {
			record["permission"] = target["permission"]
		}
		record["target"] = fields{"type": target["type"]}
		id := target[target["type"].(string)+"_id"]
		record["target"].(fields)[target["type"].(string)] = fields{"id": id}
	case "programs":
		record["name"] = body["name"]
		record["build"] = api.build
		record["provider"] = fields{"id": "pro_of_" + record["id"].(string)}
		record["draft"] = draftOf(body["from"].(fields))
	case "hubs":
		merge(record, body)
		record["$flow"] = fields{"version": nil, "audience_ids": fields{}, "config": nil}
	case "accounts":
		record["name"] = body["name"]
	case "books":
		record["name"] = body["name"]
		record["$files"] = fields{"/BOOK.md": "v1", "/template.md": "v1"}
	case "boxes":
		maps.Copy(record, body)
		if value, _ := record["value"].(fields); len(value) == 0 {
			record["value"] = nil
		}
	}
}

func draftOf(from fields) fields {
	if from["type"] == "remote" {
		return fields{"remote": fields{"url": from["url"]}}
	}
	return fields{"runtime": from["runtime"]}
}

func (api *fakeAPI) nested(record fields, path []string, r sent) (int, any) {
	switch path[0] {
	case "members":
		members := record["$members"].([]any)
		for _, id := range r.body["ids"].([]any) {
			if r.method == "POST" {
				members = append(members, id)
			} else {
				members = slices.DeleteFunc(members, func(other any) bool { return other == id })
			}
		}
		record["$members"] = members
	case "group":
		delete(record, "group")
		if r.method == "POST" {
			record["group"] = fields{"id": r.body["group_id"]}
		}
	case "files":
		return api.files(record["$files"].(fields), r)
	case "flow":
		if len(path) > 1 {
			return 200, api.previewed(r.body["config"].(fields))
		}
		if r.method == "PUT" {
			config := r.body["config"].(fields)
			ids := fields{}
			audiences, _ := config["audiences"].([]any)
			for _, audience := range audiences {
				key := audience.(fields)["key"].(string)
				ids[key] = "aud_" + key
			}
			for _, audience := range audiences {
				if api.serverDefaults {
					audience.(fields)["when_exceeded"] = "reject"
				}
			}
			before, _ := record["$flow"].(fields)
			if r.body["config"].(fields)["strict"] == true && r.body["confirm_breaking"] != true {
				return 412, fields{"code": "breaking_changes_unconfirmed", "message": "Confirm the change"}
			}
			if api.flowStatus == "failed" {
				record["$flow"] = fields{"version": fields{"status": "failed", "problems": []any{fields{"severity": "error", "message": "The code doesn't build.", "path": "audiences.0"}}},
					"audience_ids": before["audience_ids"], "config": before["config"]}
				return 200, record["$flow"]
			}
			record["$flow"] = fields{"version": fields{"status": "ready", "problems": []any{}}, "audience_ids": ids, "config": config}
		}
		return 200, record["$flow"]
	}
	return 200, present(record)
}

// files keeps an etag for each path, and changes them one after the other like the real API.
func (api *fakeAPI) files(current fields, r sent) (int, any) {
	items := []any{}
	if r.method == "GET" {
		for _, path := range slices.Sorted(maps.Keys(current)) {
			items = append(items, fields{"path": path, "etag": current[path]})
		}
		return 200, fields{"items": items}
	}

	for i, item := range r.body["changes"].([]any) {
		change := item.(fields)
		path := change["path"].(string)
		if change["if_match"] != current[path] {
			applied := ""
			if i == 1 {
				applied = " (1 earlier change was applied)"
			} else if i > 1 {
				applied = fmt.Sprintf(" (%d earlier changes were applied)", i)
			}
			return 412, fields{"code": "skill_file_changed", "message": fmt.Sprintf("changes[%d]: %q was changed%s", i, path, applied)}
		}
		if change["type"] == "delete" {
			delete(current, path)
			items = append(items, fields{"type": "delete", "path": path, "file": nil})
			continue
		}
		api.next++
		current[path] = fmt.Sprintf("v%d", api.next)
		items = append(items, fields{"type": "put", "path": path, "file": fields{"path": path, "etag": current[path]}})
	}
	return 200, fields{"items": items}
}

// editFile is somebody else at work. An empty etag deletes the file.
func (api *fakeAPI) editFile(id, path, etag string) {
	api.mutex.Lock()
	defer api.mutex.Unlock()
	if files := api.records[id]["$files"].(fields); etag == "" {
		delete(files, path)
	} else {
		files[path] = etag
	}
}

func (api *fakeAPI) page(items []any, r sent) fields {
	start := 0
	if after := r.query["after"]; len(after) > 0 {
		start = slices.IndexFunc(items, func(item any) bool { return item.(fields)["id"] == after[0] }) + 1
	}
	end := min(start+api.pageSize, len(items))
	pagination := fields{"has_more_after": end < len(items)}
	if end < len(items) {
		pagination["after"] = items[end-1].(fields)["id"]
	}
	return fields{"items": items[start:end], "pagination": pagination}
}

// merge is a PATCH. Objects are merged one level deep.
func merge(record, body fields) {
	for name, value := range body {
		if name == "settings" && record[name] != nil {
			inner := maps.Clone(record[name].(fields))
			maps.Copy(inner, value.(fields))
			record[name] = inner
			continue
		}
		record[name] = value
	}
}

// present is the shape of a response, which isn't the one of a request.
func present(record fields) fields {
	result := fields{}
	for name, value := range record {
		switch name {
		case "$members", "$flow", "$files", "config", "origin", "kind":
		case "provider_id":
			ids := map[any]string{"github": "pro_1", "pro_1": "pro_1", "linear": "pro_2", "pro_2": "pro_2"}
			result["provider"] = fields{"id": ids[value]}
		case "filters":
			result["filter"] = fields{"type": "filter", "filters": value}
			if value == nil {
				result["filter"] = fields{"type": "allow_all"}
			}
		case "order":
			items := []any{}
			for _, id := range value.([]any) {
				items = append(items, fields{"id": id})
			}
			result["order"] = items
		case "items":
			items, _ := value.([]any)
			items = slices.Clone(items)
			slices.Reverse(items)
			result["items"] = items
		case "tags":
			tags, _ := value.([]any)
			tags = slices.Clone(tags)
			slices.Reverse(tags)
			result["tags"] = tags
		case "steps":
			steps, _ := value.([]any)
			items := []any{}
			for _, step := range steps {
				item := maps.Clone(step.(fields))
				if item["key"] == nil {
					item["key"] = item["type"]
				}
				items = append(items, item)
			}
			result["steps"] = items
		default:
			result[name] = value
		}
	}
	return result
}

// writes are the requests that change something, since the last call.
func (api *fakeAPI) writes() []sent {
	api.mutex.Lock()
	defer api.mutex.Unlock()
	result := []sent{}
	for _, request := range api.log {
		if request.method != "GET" && !strings.HasSuffix(request.path, "/preview") {
			result = append(result, request)
		}
	}
	api.log = nil
	return result
}

func (api *fakeAPI) change(id string, values fields) {
	api.mutex.Lock()
	defer api.mutex.Unlock()
	merge(api.records[id], values)
}

func (api *fakeAPI) setIntercept(intercept func(w http.ResponseWriter, request sent) bool) {
	api.mutex.Lock()
	defer api.mutex.Unlock()
	api.intercept = intercept
}

// previewed has a warning always, breaks something if `strict` is on, and refuses the key `bad`.
func (api *fakeAPI) previewed(config fields) fields {
	problems := []any{fields{"severity": "warning", "code": "w", "message": "Two tools disappear.", "path": nil}}
	audiences, _ := config["audiences"].([]any)
	for i, audience := range audiences {
		if audience.(fields)["key"] == "bad" {
			problems = append(problems, fields{"severity": "error", "code": "e", "message": "This key is taken.", "path": fmt.Sprintf("audiences.%d.key", i)})
		}
	}
	result := fields{"has_changes": true, "problems": problems, "diff": nil}
	if config["strict"] == true {
		result["diff"] = fields{"breaking": true, "changes": []any{
			fields{"kind": "tool_removed", "breaking": true, "exposed_name": "search"},
			fields{"kind": "tool_added", "breaking": false, "exposed_name": "find"}}}
	}
	return result
}
