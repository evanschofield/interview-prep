package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/schemas"
)

// Report lists what was checked and every mistake found.
type Report struct {
	Counts   map[string]int
	Problems []string
}

type link struct{ file, kind, slug string }

type checker struct {
	schemas map[string]*jsonschema.Schema
	report  Report
	ids     map[string]string
	slugs   map[string]bool
	links   []link
}

var (
	rawHTML   = regexp.MustCompile(`(?i)</?(script|iframe|img|div|span|style|a|p|br|table|object|embed|svg)\b[^>]*>`)
	fence     = regexp.MustCompile("(?ms)^```([a-z]*)[^\n]*\n.*?^```")
	languages = []string{"python", "java", "cpp", "typescript"}
)

func checkContent(content fs.FS) (Report, error) {
	c := &checker{
		schemas: map[string]*jsonschema.Schema{},
		report:  Report{Counts: map[string]int{}},
		ids:     map[string]string{},
		slugs:   map[string]bool{},
	}
	for _, name := range []string{"problem", "lesson", "rapid-fire", "system-design"} {
		s, err := compile(name)
		if err != nil {
			return Report{}, err
		}
		c.schemas[name] = s
	}
	err := fs.WalkDir(content, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return err
		}
		data, err := fs.ReadFile(content, file)
		if err != nil {
			return err
		}
		c.file(file, data)
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	for _, l := range c.links {
		if !c.slugs[l.kind+"/"+l.slug] {
			c.fail(l.file, "links to missing %s %q", l.kind, l.slug)
		}
	}
	return c.report, nil
}

func compile(name string) (*jsonschema.Schema, error) {
	data, err := schemas.FS.ReadFile(name + ".schema.json")
	if err != nil {
		return nil, err
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s schema: %w", name, err)
	}
	comp := jsonschema.NewCompiler()
	if err := comp.AddResource(name, doc); err != nil {
		return nil, err
	}
	return comp.Compile(name)
}

func (c *checker) fail(file, format string, args ...any) {
	c.report.Problems = append(c.report.Problems, file+": "+fmt.Sprintf(format, args...))
}

func (c *checker) file(file string, data []byte) {
	top, _, _ := strings.Cut(file, "/")
	ext := path.Ext(file)
	switch {
	case top == "problems" && (ext == ".yaml" || ext == ".json"):
		c.problem(file, data)
	case top == "lessons" && ext == ".md":
		c.lesson(file, data)
	case top == "rapid-fire" && ext == ".yaml":
		c.rapidFire(file, data)
	case top == "system-design" && ext == ".yaml":
		c.design(file, data)
	default:
		c.fail(file, "unexpected file")
	}
}

// load validates data against a schema and decodes it into out. It reports whether both worked.
func (c *checker) load(kind, file string, data []byte, out any) bool {
	js := data
	if path.Ext(file) != ".json" {
		var err error
		if js, err = yaml.YAMLToJSON(data); err != nil {
			c.fail(file, "invalid YAML: %v", err)
			return false
		}
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(js))
	if err != nil {
		c.fail(file, "invalid JSON: %v", err)
		return false
	}
	if err := c.schemas[kind].Validate(doc); err != nil {
		c.fail(file, "%v", err)
		return false
	}
	if err := json.Unmarshal(js, out); err != nil {
		c.fail(file, "decode: %v", err)
		return false
	}
	return true
}

func (c *checker) register(kind, file, id, slug string) {
	if other, dup := c.ids[id]; dup {
		c.fail(file, "ID %s is also used by %s", id, other)
	}
	c.ids[id] = file
	if slug == "" {
		return
	}
	if name := strings.TrimSuffix(path.Base(file), path.Ext(file)); name != slug {
		c.fail(file, "file name must match slug %q", slug)
	}
	if c.slugs[kind+"/"+slug] {
		c.fail(file, "slug %q is repeated", slug)
	}
	c.slugs[kind+"/"+slug] = true
}

func (c *checker) problem(file string, data []byte) {
	var p problem.Problem
	if !c.load("problem", file, data, &p) {
		return
	}
	c.report.Counts["problem"]++
	c.register("problem", file, p.ID, p.Slug)
	if bank := path.Base(path.Dir(file)); !strings.HasPrefix(p.ID, bank+"-") {
		c.fail(file, "ID %s doesn't belong in %s", p.ID, bank)
	}
	if rawHTML.MatchString(p.Statement) {
		c.fail(file, "statement contains raw HTML")
	}
	if err := problem.Check(&p); err != nil {
		c.fail(file, "%v", err)
	}
}

func (c *checker) lesson(file string, data []byte) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	front, body, found := strings.Cut(rest, "\n---\n")
	if !ok || !found {
		c.fail(file, "missing front matter")
		return
	}
	var l struct {
		ID              string   `json:"id"`
		Slug            string   `json:"slug"`
		Section         string   `json:"section"`
		HasCode         bool     `json:"has_code"`
		RelatedLessons  []string `json:"related_lessons"`
		RelatedProblems []string `json:"related_problems"`
	}
	if !c.load("lesson", file, []byte(front), &l) {
		return
	}
	c.report.Counts["lesson"]++
	c.register("lesson", file, l.ID, l.Slug)
	if path.Base(path.Dir(file)) != l.Section {
		c.fail(file, "must be in lessons/%s", l.Section)
	}
	for _, s := range l.RelatedLessons {
		c.links = append(c.links, link{file, "lesson", s})
	}
	for _, s := range l.RelatedProblems {
		c.links = append(c.links, link{file, "problem", s})
	}
	have := map[string]bool{}
	for _, m := range fence.FindAllStringSubmatch(body, -1) {
		have[m[1]] = true
	}
	for _, lang := range languages {
		if l.HasCode && !have[lang] {
			c.fail(file, "has_code is true but there is no %s block", lang)
		}
	}
	if m := rawHTML.FindString(fence.ReplaceAllString(body, "")); m != "" {
		c.fail(file, "raw HTML outside code: %s", m)
	}
}

func (c *checker) rapidFire(file string, data []byte) {
	var f struct {
		Topic     string `json:"topic"`
		Questions []struct {
			ID          string   `json:"id"`
			Answer      string   `json:"answer"`
			Distractors []string `json:"distractors"`
			Lesson      string   `json:"lesson"`
		} `json:"questions"`
	}
	if !c.load("rapid-fire", file, data, &f) {
		return
	}
	if f.Topic != strings.TrimSuffix(path.Base(file), ".yaml") {
		c.fail(file, "file name must match topic %q", f.Topic)
	}
	for _, q := range f.Questions {
		c.report.Counts["rapid-fire"]++
		c.register("rapid-fire", file, q.ID, "")
		c.links = append(c.links, link{file, "lesson", q.Lesson})
		for _, d := range q.Distractors {
			if strings.EqualFold(strings.TrimSpace(d), strings.TrimSpace(q.Answer)) {
				c.fail(file, "%s: a wrong option equals the answer", q.ID)
			}
		}
	}
}

func (c *checker) design(file string, data []byte) {
	var d struct {
		ID             string   `json:"id"`
		Slug           string   `json:"slug"`
		RelatedLessons []string `json:"related_lessons"`
	}
	if !c.load("system-design", file, data, &d) {
		return
	}
	c.report.Counts["system-design"]++
	c.register("system-design", file, d.ID, d.Slug)
	for _, s := range d.RelatedLessons {
		c.links = append(c.links, link{file, "lesson", s})
	}
}
