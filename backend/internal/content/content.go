// Package content loads and validates the problems, lessons, questions and design prompts.
package content

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"runtime"
	"slices"
	"sync"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/evanschofield/interview-prep/internal/problem"
	"github.com/evanschofield/interview-prep/schemas"
)

// Lesson mirrors schemas/lesson.schema.json, plus the Markdown body.
type Lesson struct {
	ID              string     `json:"id"`
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Section         string     `json:"section"`
	Order           int        `json:"order"`
	Summary         string     `json:"summary"`
	Minutes         int        `json:"minutes"`
	Visualization   string     `json:"visualization"`
	RelatedLessons  []string   `json:"related_lessons"`
	RelatedProblems []string   `json:"related_problems"`
	RapidFireTopics []string   `json:"rapid_fire_topics"`
	SelfCheck       []Question `json:"self_check"`
	Body            string     `json:"-"`
}

// Question is a question with its answer, in a self-check or a design clarification.
type Question struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// QuickQuestion is one rapid fire question. Topic comes from its file.
type QuickQuestion struct {
	ID          string   `json:"id"`
	Topic       string   `json:"-"`
	Format      string   `json:"format"`
	Difficulty  string   `json:"difficulty"`
	Prompt      string   `json:"prompt"`
	Answer      string   `json:"answer"`
	Distractors []string `json:"distractors"`
	Explanation string   `json:"explanation"`
	Lesson      string   `json:"lesson"`
}

// Stages holds one text per stage of a system design round.
type Stages struct {
	Requirements string `json:"requirements"`
	Estimates    string `json:"estimates"`
	API          string `json:"api"`
	DataModel    string `json:"data_model"`
	HighLevel    string `json:"high_level"`
	DeepDives    string `json:"deep_dives"`
	TradeOffs    string `json:"trade_offs"`
}

// RubricItem is one thing that a good design covers.
type RubricItem struct {
	ID        string `json:"id"`
	Stage     string `json:"stage"`
	Criterion string `json:"criterion"`
	LookFor   string `json:"look_for"`
}

// Alternative is a different choice and when it is better.
type Alternative struct {
	Choice     string `json:"choice"`
	WhenBetter string `json:"when_better"`
}

// Design mirrors schemas/system-design.schema.json.
type Design struct {
	ID             string       `json:"id"`
	Slug           string       `json:"slug"`
	Title          string       `json:"title"`
	Difficulty     string       `json:"difficulty"`
	Categories     []string     `json:"categories"`
	Prompt         string       `json:"prompt"`
	Clarifications []Question   `json:"clarifications"`
	StageGuidance  Stages       `json:"stage_guidance"`
	Rubric         []RubricItem `json:"rubric"`
	FollowUps      []string     `json:"follow_ups"`
	SampleAnswer   struct {
		Stages       Stages        `json:"stages"`
		Alternatives []Alternative `json:"alternatives"`
	} `json:"sample_answer"`
}

// Library is all content, sorted for display. It never changes after Load.
type Library struct {
	Problems  []*problem.Problem
	Lessons   []*Lesson
	Questions []*QuickQuestion
	Designs   []*Design

	problems     map[string]*problem.Problem
	lessons      map[string]*Lesson
	questions    map[string]*QuickQuestion
	designs      map[string]*Design
	problemsByID map[string]*problem.Problem
	lessonsByID  map[string]*Lesson
	designsByID  map[string]*Design
}

// Problem returns the problem with a slug, or nil.
func (l *Library) Problem(slug string) *problem.Problem { return l.problems[slug] }

// ProblemByID returns the problem with an ID, or nil.
func (l *Library) ProblemByID(id string) *problem.Problem { return l.problemsByID[id] }

// Lesson returns the lesson with a slug, or nil.
func (l *Library) Lesson(slug string) *Lesson { return l.lessons[slug] }

// LessonByID returns the lesson with an ID, or nil.
func (l *Library) LessonByID(id string) *Lesson { return l.lessonsByID[id] }

// Question returns the rapid fire question with an ID, or nil.
func (l *Library) Question(id string) *QuickQuestion { return l.questions[id] }

// Design returns the design prompt with a slug, or nil.
func (l *Library) Design(slug string) *Design { return l.designs[slug] }

// DesignByID returns the design prompt with an ID, or nil.
func (l *Library) DesignByID(id string) *Design { return l.designsByID[id] }

// sections is the sidebar order.
var sections = []string{"foundations", "data-structures", "algorithms", "system-design", "core-cs", "interview"}

// Load reads and validates every file in the directories of fsys. It reports all invalid files, not only the first.
func Load(fsys fs.FS) (*Library, error) {
	l := &Library{}
	var errs []error
	for _, dir := range []struct {
		name, schema string
		exts         []string
		parse        func(file string, js, body []byte) (func(), error)
	}{
		{"problems", "problem", []string{".yaml", ".json"}, l.parseProblem},
		{"lessons", "lesson", []string{".md"}, l.parseLesson},
		{"rapid-fire", "rapid-fire", []string{".yaml"}, l.parseQuestions},
		{"system-design", "system-design", []string{".yaml"}, l.parseDesign},
	} {
		schema, err := compile(dir.schema)
		if err != nil {
			return nil, err
		}
		files, err := list(fsys, dir.name, dir.exts)
		if err != nil {
			return nil, err
		}
		errs = append(errs, eachFile(files, func(file string) (func(), error) {
			data, err := fs.ReadFile(fsys, file)
			if err != nil {
				return nil, err
			}
			js, body, err := toJSON(file, data)
			if err != nil {
				return nil, err
			}
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(js))
			if err != nil {
				return nil, err
			}
			if err := schema.Validate(doc); err != nil {
				return nil, err
			}
			return dir.parse(file, js, body)
		})...)
	}
	errs = append(errs, l.index()...)
	if err := errors.Join(errs...); err != nil {
		return nil, fmt.Errorf("load content: %w", err)
	}
	return l, nil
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
	c := jsonschema.NewCompiler()
	if err := c.AddResource(name, doc); err != nil {
		return nil, err
	}
	return c.Compile(name)
}

// list returns the files below dir with one of the extensions. A missing directory has no files.
func list(fsys fs.FS, dir string, exts []string) ([]string, error) {
	var files []string
	err := fs.WalkDir(fsys, dir, func(file string, d fs.DirEntry, err error) error {
		if file == dir && errors.Is(err, fs.ErrNotExist) {
			return fs.SkipAll
		}
		if err != nil {
			return err
		}
		if !d.IsDir() && slices.Contains(exts, path.Ext(file)) {
			files = append(files, file)
		}
		return nil
	})
	return files, err
}

// eachFile parses files in parallel, because validating more than a thousand takes seconds on one core.
// parse returns a function that stores its result. Those run one at a time, in file order.
func eachFile(files []string, parse func(string) (func(), error)) []error {
	stores := make([]func(), len(files))
	errs := make([]error, len(files))
	next := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(files)) {
		wg.Go(func() {
			for i := range next {
				if stores[i], errs[i] = parse(files[i]); errs[i] != nil {
					errs[i] = fmt.Errorf("%s: %w", files[i], errs[i])
				}
			}
		})
	}
	for i := range files {
		next <- i
	}
	close(next)
	wg.Wait()
	for i, store := range stores {
		if errs[i] == nil {
			store()
		}
	}
	return errs
}

// toJSON returns the data to validate, and the text after the front matter of a Markdown file.
func toJSON(file string, data []byte) (js, body []byte, err error) {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	switch path.Ext(file) {
	case ".json":
		return data, nil, nil
	case ".md":
		rest, ok := bytes.CutPrefix(data, []byte("---\n"))
		front, text, found := bytes.Cut(rest, []byte("\n---\n"))
		if !ok || !found {
			return nil, nil, errors.New("missing front matter")
		}
		data, body = front, bytes.TrimSpace(text)
	}
	js, err = yaml.YAMLToJSON(data)
	return js, body, err
}

func (l *Library) parseProblem(_ string, js, _ []byte) (func(), error) {
	p := &problem.Problem{}
	if err := json.Unmarshal(js, p); err != nil {
		return nil, err
	}
	// problem.Check isn't repeated here. It builds every generated test, which takes seconds for a full bank, and
	// tools/content-check runs it on the same files before a release.
	return func() { l.Problems = append(l.Problems, p) }, nil
}

func (l *Library) parseLesson(_ string, js, body []byte) (func(), error) {
	v := &Lesson{Body: string(body) + "\n"}
	return func() { l.Lessons = append(l.Lessons, v) }, json.Unmarshal(js, v)
}

func (l *Library) parseDesign(_ string, js, _ []byte) (func(), error) {
	d := &Design{}
	return func() { l.Designs = append(l.Designs, d) }, json.Unmarshal(js, d)
}

func (l *Library) parseQuestions(_ string, js, _ []byte) (func(), error) {
	var f struct {
		Topic     string           `json:"topic"`
		Questions []*QuickQuestion `json:"questions"`
	}
	if err := json.Unmarshal(js, &f); err != nil {
		return nil, err
	}
	for _, q := range f.Questions {
		q.Topic = f.Topic
	}
	return func() { l.Questions = append(l.Questions, f.Questions...) }, nil
}

// index sorts everything, builds the lookups and checks that IDs and slugs are unique.
func (l *Library) index() []error {
	slices.SortStableFunc(l.Lessons, func(a, b *Lesson) int {
		return cmp.Or(cmp.Compare(slices.Index(sections, a.Section), slices.Index(sections, b.Section)),
			cmp.Compare(a.Order, b.Order), cmp.Compare(a.Slug, b.Slug))
	})
	slices.SortStableFunc(l.Problems, func(a, b *problem.Problem) int {
		// "core" sorts after "community", but it is the default bank and comes first.
		return cmp.Or(cmp.Compare(b.Source.Bank, a.Source.Bank), cmp.Compare(a.ID, b.ID))
	})
	slices.SortStableFunc(l.Designs, func(a, b *Design) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortStableFunc(l.Questions, func(a, b *QuickQuestion) int { return cmp.Compare(a.ID, b.ID) })

	var errs []error
	l.problems, errs = lookup(errs, l.Problems, func(p *problem.Problem) string { return p.Slug })
	l.problemsByID, errs = lookup(errs, l.Problems, func(p *problem.Problem) string { return p.ID })
	l.lessons, errs = lookup(errs, l.Lessons, func(v *Lesson) string { return v.Slug })
	l.lessonsByID, errs = lookup(errs, l.Lessons, func(v *Lesson) string { return v.ID })
	l.designs, errs = lookup(errs, l.Designs, func(d *Design) string { return d.Slug })
	l.designsByID, errs = lookup(errs, l.Designs, func(d *Design) string { return d.ID })
	l.questions, errs = lookup(errs, l.Questions, func(q *QuickQuestion) string { return q.ID })
	return errs
}

func lookup[T any](errs []error, items []T, key func(T) string) (map[string]T, []error) {
	m := make(map[string]T, len(items))
	for _, item := range items {
		k := key(item)
		if _, dup := m[k]; dup {
			errs = append(errs, fmt.Errorf("%q is used twice", k))
		}
		m[k] = item
	}
	return m, errs
}
