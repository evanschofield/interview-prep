package problem

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Check reports problems that the JSON Schema can't express, such as a value that doesn't match its declared type.
func Check(p *Problem) error {
	var errs []error
	seen := map[string]string{}
	samples := 0
	for _, t := range p.Tests {
		if _, dup := seen[t.ID]; dup {
			errs = append(errs, fmt.Errorf("test %s: repeated ID", t.ID))
		}
		seen[t.ID] = t.Visibility
		if t.Visibility == "sample" {
			samples++
		}
		if err := checkTest(p.Signature, t); err != nil {
			errs = append(errs, fmt.Errorf("test %s: %w", t.ID, err))
		}
	}
	if samples == 0 {
		errs = append(errs, errors.New("no sample tests"))
	}
	for _, e := range p.Examples {
		if seen[e.TestID] != "sample" {
			errs = append(errs, fmt.Errorf("example %s isn't a sample test", e.TestID))
		}
	}
	accepted := false
	for _, s := range p.Solutions {
		accepted = accepted || s.ExpectedVerdict == "" || s.ExpectedVerdict == "accepted"
	}
	if !accepted {
		errs = append(errs, errors.New("no solution is expected to be accepted"))
	}
	return errors.Join(errs...)
}

func checkTest(s Signature, t Test) error {
	if s.Kind == "class" {
		if t.Calls == nil {
			return errors.New("class problems need constructor_args and calls")
		}
		if _, err := EncodeArgs(s.Constructor, t.ConstructorArgs); err != nil {
			return fmt.Errorf("constructor: %w", err)
		}
		for i, c := range t.Calls {
			if err := checkCall(s, c); err != nil {
				return fmt.Errorf("call %d: %w", i, err)
			}
		}
		return nil
	}
	args := t.Args
	if t.Generator != nil {
		var err error
		if args, err = Generate(*t.Generator); err != nil {
			return err
		}
	}
	if _, err := EncodeArgs(s.Params, args); err != nil {
		return err
	}
	if _, err := Encode(s.Returns, t.Expected); err != nil {
		return fmt.Errorf("expected: %w", err)
	}
	return nil
}

func checkCall(s Signature, c Call) error {
	for _, m := range s.Methods {
		if m.Name != c.Method {
			continue
		}
		if _, err := EncodeArgs(m.Params, c.Args); err != nil {
			return fmt.Errorf("%s: %w", m.Name, err)
		}
		if m.Returns.Kind == KindVoid {
			var v any
			if err := json.Unmarshal(c.Expected, &v); err != nil || v != nil {
				return fmt.Errorf("%s returns nothing, so expected must be null", m.Name)
			}
			return nil
		}
		if _, err := Encode(m.Returns, c.Expected); err != nil {
			return fmt.Errorf("%s expected: %w", m.Name, err)
		}
		return nil
	}
	return fmt.Errorf("unknown method %q", c.Method)
}
