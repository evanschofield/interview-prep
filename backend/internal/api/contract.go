package api

import (
	"bytes"
	_ "embed" // For the contract.
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 -config oapi-codegen.yaml ../../../api/openapi.yaml
//go:generate cp ../../../api/openapi.yaml openapi.gen.yaml

// openapi is a copy of api/openapi.yaml, because Go can't embed a file from a parent directory. A test compares them.
//
//go:embed openapi.gen.yaml
var openapi []byte

const basePath = "/api/v1"

const (
	defaultBodyLimit = 1 << 20
	// A character can take 12 bytes as escaped JSON, and a run has up to 11 texts of 65,536 characters.
	runBodyLimit    = 9 << 20
	designBodyLimit = 8 << 20
	importBodyLimit = 64 << 20
)

var bodyLimits = map[string]int64{
	"runCode": runBodyLimit, "saveDesignAttempt": designBodyLimit, "importData": importBodyLimit,
}

type parameter struct {
	name    string
	query   bool
	integer bool
	schema  *jsonschema.Schema
}

type operation struct {
	id        string
	params    []parameter
	body      *jsonschema.Schema
	bodyLimit int64
	// responses is by status, with "default" for errors. Only JSON responses have one.
	responses map[string]*jsonschema.Schema
}

// contract validates requests against api/openapi.yaml, so a rule in it can't be forgotten in a handler.
type contract struct {
	compiler   *jsonschema.Compiler
	operations map[string]*operation // By mux pattern, such as "GET /api/v1/problems/{slug}".
}

func loadContract() (*contract, error) {
	js, err := yaml.YAMLToJSON(openapi)
	if err != nil {
		return nil, fmt.Errorf("parse contract: %w", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(js))
	if err != nil {
		return nil, err
	}
	c := &contract{compiler: jsonschema.NewCompiler(), operations: map[string]*operation{}}
	c.compiler.AssertFormat()
	if err := c.compiler.AddResource("openapi.json", doc); err != nil {
		return nil, err
	}
	type media struct {
		Content map[string]json.RawMessage `json:"content"`
	}
	type param struct {
		Ref    string `json:"$ref"`
		Name   string `json:"name"`
		In     string `json:"in"`
		Schema struct {
			Type any `json:"type"`
		} `json:"schema"`
	}
	var spec struct {
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Parameters map[string]param `json:"parameters"`
		} `json:"components"`
	}
	if err := json.Unmarshal(js, &spec); err != nil {
		return nil, err
	}
	addParams := func(op *operation, raw json.RawMessage, pointer ...string) error {
		var params []param
		if raw == nil {
			return nil
		}
		if err := json.Unmarshal(raw, &params); err != nil {
			return err
		}
		for i, p := range params {
			at := append(pointer, "parameters", strconv.Itoa(i))
			if name, ok := strings.CutPrefix(p.Ref, "#/components/parameters/"); ok {
				p, at = spec.Components.Parameters[name], []string{"components", "parameters", name}
			}
			schema, err := c.schema(append(at, "schema")...)
			if err != nil {
				return err
			}
			op.params = append(op.params, parameter{p.Name, p.In == "query", p.Schema.Type == "integer", schema})
		}
		return nil
	}
	for path, item := range spec.Paths {
		for method, raw := range item {
			if method == "parameters" {
				continue
			}
			var o struct {
				ID         string           `json:"operationId"`
				Parameters json.RawMessage  `json:"parameters"`
				Body       *media           `json:"requestBody"`
				Responses  map[string]media `json:"responses"`
			}
			if err := json.Unmarshal(raw, &o); err != nil {
				return nil, fmt.Errorf("%s %s: %w", method, path, err)
			}
			op := &operation{id: o.ID, bodyLimit: defaultBodyLimit, responses: map[string]*jsonschema.Schema{}}
			if n, ok := bodyLimits[o.ID]; ok {
				op.bodyLimit = n
			}
			err := errors.Join(addParams(op, item["parameters"], "paths", path), addParams(op, o.Parameters, "paths", path, method))
			if err != nil {
				return nil, err
			}
			if o.Body != nil {
				if op.body, err = c.schema("paths", path, method, "requestBody", "content", "application/json", "schema"); err != nil {
					return nil, err
				}
			}
			for status, r := range o.Responses {
				if r.Content["application/json"] == nil {
					continue
				}
				if op.responses[status], err = c.schema("paths", path, method, "responses", status, "content", "application/json", "schema"); err != nil {
					return nil, err
				}
			}
			if op.responses["default"], err = c.component("Error"); err != nil {
				return nil, err
			}
			c.operations[strings.ToUpper(method)+" "+basePath+path] = op
		}
	}
	return c, nil
}

func (c *contract) component(name string) (*jsonschema.Schema, error) {
	return c.schema("components", "schemas", name)
}

// schema compiles the schema at a JSON pointer in the contract.
func (c *contract) schema(pointer ...string) (*jsonschema.Schema, error) {
	escape := strings.NewReplacer("~", "~0", "/", "~1")
	var b strings.Builder
	for _, part := range pointer {
		b.WriteString("/" + url.PathEscape(escape.Replace(part)))
	}
	return c.compiler.Compile("openapi.json#" + b.String())
}

// check validates one value and describes the first mistake by its position. It never repeats the value.
func check(schema *jsonschema.Schema, value any) error {
	err := schema.Validate(value)
	if err == nil {
		return nil
	}
	var invalid *jsonschema.ValidationError
	if !errors.As(err, &invalid) {
		return err
	}
	for len(invalid.Causes) > 0 {
		invalid = invalid.Causes[0]
	}
	where := "the request"
	if len(invalid.InstanceLocation) > 0 {
		where = "/" + strings.Join(invalid.InstanceLocation, "/")
		if len(where) > 100 {
			where = where[:100]
		}
	}
	return badRequest("invalid_request", "Invalid or missing value in "+strings.ToValidUTF8(where, "")+".")
}

// validate is middleware that rejects a request that doesn't match the contract.
func (s *Server) validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		op := s.contract.operations[r.Pattern]
		if op == nil {
			s.fail(w, r, fmt.Errorf("no contract for pattern %q", r.Pattern))
			return
		}
		if err := op.checkParams(r); err != nil {
			s.fail(w, r, err)
			return
		}
		if op.body != nil {
			body, err := op.readBody(w, r)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		next.ServeHTTP(w, r)
	})
}

func (op *operation) checkParams(r *http.Request) error {
	for _, p := range op.params {
		text := r.PathValue(p.name)
		if p.query {
			if !r.URL.Query().Has(p.name) {
				continue // The generated wrapper has already rejected a missing required parameter.
			}
			text = r.URL.Query().Get(p.name)
		}
		var value any = text
		if p.integer {
			value = json.Number(text)
			if _, err := strconv.ParseInt(text, 10, 64); err != nil {
				return badRequest("invalid_request", "Invalid value for "+p.name+".")
			}
		}
		if check(p.schema, value) != nil {
			return badRequest("invalid_request", "Invalid value for "+p.name+".")
		}
	}
	return nil
}

func (op *operation) readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		return nil, &apiError{http.StatusUnsupportedMediaType, "unsupported_media_type", "Send JSON with Content-Type: application/json."}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, op.bodyLimit))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, &apiError{http.StatusRequestEntityTooLarge, "too_large", "The request is too large."}
		}
		return nil, badRequest("invalid_request", "The request body could not be read.")
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(body))
	if err != nil {
		return nil, badRequest("invalid_request", "The request body isn't valid JSON.")
	}
	return body, check(op.body, doc)
}

// decode reads a body that validate has already checked.
func decode[T any](r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(r.Body)
	dec.UseNumber() // Keeps canvas and import numbers exact.
	err := dec.Decode(&v)
	return v, err
}
