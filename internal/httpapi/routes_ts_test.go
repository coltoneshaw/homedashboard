package httpapi

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// routesFile is the route table the frontend calls the API through, from
// this package's directory. It is written from the same document as
// api/openapi.json, by the same `make openapi`, and held current by the same
// test.
const routesFile = "../../web/src/lib/routes.ts"

// wireFile is the generated body types the table refers to.
const wireFile = "../../web/src/lib/wire.ts"

var wireExport = regexp.MustCompile(`(?m)^export (?:interface|type) (\w+)`)

// routesTS writes the route table for a parsed OpenAPI document: every
// operation by "METHOD /path", with the types of its path parameters,
// its query, its body and its answer. The body types are the ones `make
// types` generates from internal/wire; an operation whose body is declared
// anywhere else cannot be typed, and fails the test.
func routesTS(t *testing.T, doc map[string]any) string {
	t.Helper()
	wire, err := os.ReadFile(wireFile)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, m := range wireExport.FindAllStringSubmatch(string(wire), -1) {
		known[m[1]] = true
	}
	used := map[string]bool{}
	// named is the wire type a schema refers to, or "" when it is not one.
	named := func(route string, content any) string {
		body, _ := content.(map[string]any)
		js, _ := body["application/json"].(map[string]any)
		if js == nil {
			js, _ = body["application/problem+json"].(map[string]any)
		}
		schema, _ := js["schema"].(map[string]any)
		ref, _ := schema["$ref"].(string)
		name := ref[strings.LastIndex(ref, "/")+1:]
		if name == "" {
			return ""
		}
		if !known[name] {
			t.Errorf("%s uses %s, which is not in web/src/lib/wire.ts: declare request and response bodies "+
				"in internal/wire and run `make types`", route, name)
		}
		used[name] = true
		return name
	}
	scalar := func(schema map[string]any) string {
		if values, ok := schema["enum"].([]any); ok {
			parts := make([]string, 0, len(values))
			for _, v := range values {
				parts = append(parts, fmt.Sprintf("'%v'", v))
			}
			return strings.Join(parts, " | ")
		}
		switch schema["type"] {
		case "integer", "number":
			return "number"
		case "boolean":
			return "boolean"
		default:
			return "string"
		}
	}

	paths, _ := doc["paths"].(map[string]any)
	var lines, touched, same, bytesRoutes []string
	for path, item := range paths {
		ops, _ := item.(map[string]any)
		for method, raw := range ops {
			op, _ := raw.(map[string]any)
			route := strings.ToUpper(method) + " " + path
			responses, _ := op["responses"].(map[string]any)
			answer, isStream, isBytes := "void", false, false
			for code, r := range responses {
				if !strings.HasPrefix(code, "2") {
					continue
				}
				content, has := r.(map[string]any)["content"].(map[string]any)
				if !has {
					continue
				}
				if _, isObject := content["application/json"]; !isObject {
					// Bytes (a picture, a file) are fetched as a Blob; a stream
					// is read with EventSource and is not called at all.
					if _, sse := content["text/event-stream"]; sse {
						isStream = true
					}
					answer = "Blob"
					isBytes = true
					continue
				}
				answer = named(route, content)
			}
			if isStream {
				continue
			}
			if isBytes {
				bytesRoutes = append(bytesRoutes, "  | '"+route+"'")
			}
			var pathParams, query []string
			queryNeeded := false
			params, _ := op["parameters"].([]any)
			for _, p := range params {
				param, _ := p.(map[string]any)
				schema, _ := param["schema"].(map[string]any)
				name, _ := param["name"].(string)
				required, _ := param["required"].(bool)
				switch param["in"] {
				case "path":
					pathParams = append(pathParams, name+": "+scalar(schema))
				case "query":
					mark := "?"
					if required {
						mark, queryNeeded = "", true
					}
					query = append(query, name+mark+": "+scalar(schema))
				}
			}
			sort.Strings(pathParams)
			sort.Strings(query)
			var fields []string
			if len(pathParams) > 0 {
				fields = append(fields, "path: { "+strings.Join(pathParams, "; ")+" }")
			}
			if len(query) > 0 {
				mark := "?"
				if queryNeeded {
					mark = ""
				}
				fields = append(fields, "query"+mark+": { "+strings.Join(query, "; ")+" }")
			}
			if body, ok := op["requestBody"].(map[string]any); ok {
				if name := named(route, body["content"]); name != "" {
					fields = append(fields, "body: "+name)
				}
			}
			fields = append(fields, "response: "+answer)
			if topics, ok := op["x-topics"].([]any); ok && len(topics) > 0 {
				quoted := make([]string, 0, len(topics))
				for _, topic := range topics {
					quoted = append(quoted, fmt.Sprintf("'%v'", topic))
				}
				touched = append(touched, "  '"+route+"': ["+strings.Join(quoted, ", ")+"],")
			}
			if marked, _ := op["x-same-for-everyone"].(bool); marked {
				same = append(same, "  '"+route+"',")
			}
			lines = append(lines, "  '"+route+"': { "+strings.Join(fields, "; ")+" };")
		}
	}
	// By path, then method: an area's routes sit together.
	byRoute := func(of []string) {
		sort.Slice(of, func(i, j int) bool {
			a, b := strings.SplitN(of[i], " ", 5), strings.SplitN(of[j], " ", 5)
			if a[3] != b[3] {
				return a[3] < b[3]
			}
			return a[2] < b[2]
		})
	}
	byRoute(lines)
	byRoute(touched)
	byRoute(same)
	sort.Slice(bytesRoutes, func(i, j int) bool { return bytesRoutes[i] < bytesRoutes[j] })
	names := make([]string, 0, len(used))
	for name := range used {
		names = append(names, name)
	}
	sort.Strings(names)

	var out strings.Builder
	out.WriteString("// Generated from the API's OpenAPI document by `make openapi`. Do not edit.\n")
	out.WriteString("//\n// Every operation the server has, by method and path, with the types of what it\n")
	out.WriteString("// takes and what it answers. `api()` in ./api.ts is typed by it, so a path that\n")
	out.WriteString("// does not exist, a wrong body or a wrong answer type does not compile. If a\n")
	out.WriteString("// route here is wrong, fix the Go and regenerate; a test fails when they disagree.\n\n")
	out.WriteString("import type {\n")
	for _, name := range names {
		out.WriteString("  " + name + ",\n")
	}
	out.WriteString("} from './wire';\n\nexport interface Routes {\n")
	out.WriteString(strings.Join(lines, "\n"))
	out.WriteString("\n}\n\n")
	out.WriteString("// The routes that answer bytes, not JSON: `apiBlob()` takes these and `api()` takes\n")
	out.WriteString("// the rest.\n")
	out.WriteString("export type BytesRoute =\n" + strings.Join(bytesRoutes, "\n") + ";\n")
	out.WriteString("export type JsonRoute = Exclude<keyof Routes, BytesRoute>;\n\n")
	out.WriteString("// What each write makes stale: the topics its operation declares with kit.Tells\n")
	out.WriteString("// or kit.Touches. `useChange` reads the queries under them again once the\n")
	out.WriteString("// change has been made, and every other screen is told the same by the server.\n")
	out.WriteString("export const routeTopics: { readonly [R in keyof Routes]?: readonly string[] } = {\n")
	out.WriteString(strings.Join(touched, "\n"))
	out.WriteString("\n};\n\n")
	out.WriteString("// The reads whose answer is the same for every reader of a screen: kit.SameForEveryone.\n")
	out.WriteString("// What they answered stays on screen when the person signed in changes; every\n")
	out.WriteString("// other answer is dropped at once.\n")
	out.WriteString("export const routesSameForEveryone: ReadonlySet<keyof Routes> = new Set<keyof Routes>([\n")
	out.WriteString(strings.Join(same, "\n"))
	out.WriteString("\n]);\n")
	return out.String()
}

// TestRoutesTSWritesBytesRoutesAsBlob holds the shape of the route table: a
// route that answers a picture is a Blob, a JSON one is unchanged, a stream is
// left out, and the two route types tell them apart.
func TestRoutesTSWritesBytesRoutesAsBlob(t *testing.T) {
	t.Parallel()
	bytesAnswer := func(types ...string) map[string]any {
		content := map[string]any{}
		for _, ty := range types {
			content[ty] = map[string]any{"schema": map[string]any{"type": "string"}}
		}
		return map[string]any{"200": map[string]any{"content": content}}
	}
	doc := map[string]any{"paths": map[string]any{
		"/pic/{id}": map[string]any{"get": map[string]any{
			"parameters": []any{map[string]any{"in": "path", "name": "id", "required": true, "schema": map[string]any{"type": "string"}}},
			"responses":  bytesAnswer("image/jpeg", "image/png"),
		}},
		"/gone": map[string]any{"delete": map[string]any{
			"responses": map[string]any{"204": map[string]any{"description": "done"}},
		}},
		"/feed": map[string]any{"get": map[string]any{"responses": bytesAnswer("text/event-stream")}},
	}}
	got := routesTS(t, doc)
	for _, want := range []string{
		"'GET /pic/{id}': { path: { id: string }; response: Blob };",
		"'DELETE /gone': { response: void };",
		"export type BytesRoute =\n  | 'GET /pic/{id}';",
		"export type JsonRoute = Exclude<keyof Routes, BytesRoute>;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("routes.ts lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "/feed") {
		t.Errorf("a stream is in routes.ts:\n%s", got)
	}
}
