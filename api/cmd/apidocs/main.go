// Command apidocs writes the API reference from openapi.yaml.
//
// Usage: go run ./cmd/apidocs > ../docs/api-reference.md
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	api "github.com/cjrollo/reading-list/api"
)

func main() {
	if err := write(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func write(w io.Writer) error {
	spec, err := openapi3.NewLoader().LoadFromData(api.OpenAPI)
	if err != nil {
		return err
	}
	p := func(format string, args ...any) { fmt.Fprintf(w, format+"\n", args...) }
	p("# API reference\n")
	p("<!-- Generated from api/openapi.yaml by ./scripts/generate.sh. Don't edit this file. -->\n")
	p("%s\n", strings.TrimSpace(spec.Info.Description))
	p("With the app running on your computer, every path below starts with `http://localhost:8080/api/v1`.")
	for _, tag := range spec.Tags {
		p("\n## %s\n\n%s", tag.Name, tag.Description)
		for _, path := range spec.Paths.InMatchingOrder() {
			item := spec.Paths.Value(path)
			for _, method := range []string{"GET", "POST", "PATCH", "DELETE"} {
				op := item.GetOperation(method)
				if op != nil && slices.Contains(op.Tags, tag.Name) {
					operation(p, method, path, item, op)
				}
			}
		}
	}
	p("\n## Data")
	for _, name := range sorted(spec.Components.Schemas) {
		s := spec.Components.Schemas[name].Value
		p("\n### %s\n", name)
		if s.Description != "" {
			p("%s\n", s.Description)
		}
		if len(s.Properties) == 0 {
			p("%s", typeName(&openapi3.SchemaRef{Value: s}))
			continue
		}
		properties(p, s)
	}
	return nil
}

func operation(p func(string, ...any), method, path string, item *openapi3.PathItem, op *openapi3.Operation) {
	p("\n### %s\n\n`%s %s`", op.Summary, method, path)
	if op.Description != "" {
		p("\n%s", strings.TrimSpace(op.Description))
	}
	params := slices.Concat(item.Parameters, op.Parameters)
	if len(params) > 0 {
		p("\n| Parameter | In | Required | Meaning |\n| --- | --- | --- | --- |")
		for _, ref := range params {
			v := ref.Value
			p("| `%s` | %s | %s | %s |", v.Name, v.In, yesNo(v.Required), strings.TrimSpace(v.Description+" "+typeName(v.Schema)))
		}
	}
	if op.RequestBody != nil {
		schema := op.RequestBody.Value.Content["application/json"].Schema
		if schema.Ref != "" {
			p("\nSend: %s", typeName(schema))
		} else {
			p("\nSend:\n")
			properties(p, schema.Value)
		}
	}
	p("\n| Status | Answer |\n| --- | --- |")
	responses := op.Responses.Map()
	for _, status := range sorted(responses) {
		r := responses[status].Value
		answer := *r.Description
		if c := r.Content["application/json"]; c != nil {
			answer += ": " + typeName(c.Schema)
		}
		p("| %s | %s |", status, answer)
	}
}

func properties(p func(string, ...any), s *openapi3.Schema) {
	p("| Field | Type | Required | Meaning |\n| --- | --- | --- | --- |")
	for _, name := range sorted(s.Properties) {
		ref := s.Properties[name]
		p("| `%s` | %s | %s | %s |", name, typeName(ref), yesNo(slices.Contains(s.Required, name)), ref.Value.Description)
	}
}

func typeName(ref *openapi3.SchemaRef) string {
	if name := strings.TrimPrefix(ref.Ref, "#/components/schemas/"); name != "" {
		return fmt.Sprintf("[%s](#%s)", name, strings.ToLower(name))
	}
	s := ref.Value
	var name string
	switch {
	case s.Type.Is("array"):
		name = "list of " + typeName(s.Items)
	case len(s.Enum) > 0:
		var values []string
		for _, v := range s.Enum {
			values = append(values, fmt.Sprintf("`%v`", v))
		}
		name = "one of " + strings.Join(values, ", ")
	case s.Type.Is("object"):
		var fields []string
		for _, f := range sorted(s.Properties) {
			fields = append(fields, fmt.Sprintf("`%s` (%s)", f, typeName(s.Properties[f])))
		}
		name = "object with " + strings.Join(fields, ", ")
	default:
		name = strings.Join(s.Type.Slice(), "")
		if s.Format != "" {
			name += " (" + s.Format + ")"
		}
	}
	if s.Nullable {
		name += " or null"
	}
	return name
}

func sorted[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func yesNo(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}
