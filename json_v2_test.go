//go:build go1.27

package datetime_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"time"

	datetime "github.com/ltr8-io/ltr8-datetime-go"
)

// encoding/json/v2, from Go 1.27, answers otherwise in three places for the types of the library,
// and in two for the host's, which the README names.
func TestJSONV2(t *testing.T) {
	a, _ := datetime.NewDate(2026, 1, 1)

	// null sets the field to the zero Date, which v1 leaves as it was.
	v := struct{ D datetime.Date }{a}
	if err := json.Unmarshal([]byte(`{"D":null}`), &v); err != nil || v.D != (datetime.Date{}) {
		t.Errorf("null: %v, %v", v.D, err)
	}

	// A lone surrogate and an octet that is no UTF-8 are refused by the package itself, and never
	// reach UnmarshalText.
	for _, in := range []string{`{"D":"2026-01-0\ud800"}`, "{\"D\":\"2026-01-0\xff\"}"} {
		w := struct{ D datetime.Date }{a}
		err := json.Unmarshal([]byte(in), &w)
		if _, ok := errors.AsType[*jsontext.SyntacticError](err); !ok {
			t.Errorf("%q: %T %v", in, err, err)
		}
		if _, ok := errors.AsType[*datetime.ParseError](err); ok {
			t.Errorf("%q: the text reached the read", in)
		}
		if w.D != a {
			t.Errorf("%q: the field became %v", in, w.D)
		}
	}

	// A refusal is inside a *json.SemanticError, so it is found with errors.AsType and is not the
	// error itself.
	w := struct{ D datetime.Date }{a}
	err := json.Unmarshal([]byte(`{"D":"2026-02-30"}`), &w)
	if _, ok := err.(*datetime.ParseError); ok {
		t.Error("the refusal is the error itself")
	}
	if _, ok := errors.AsType[*json.SemanticError](err); !ok {
		t.Errorf("%T %v", err, err)
	}
	refusal, ok := errors.AsType[*datetime.ParseError](err)
	if !ok || refusal.Reason != datetime.ReasonDay || refusal.Index != 8 {
		t.Errorf("%v", err)
	}
	long := struct{ P datetime.Period }{}
	err = json.Unmarshal([]byte(`{"P":"P`+strings.Repeat("0", 100)+`1M"}`), &long)
	if c, ok := errors.AsType[*datetime.ConstraintError](err); !ok || c.Constraint != datetime.ConstraintMaxLength {
		t.Errorf("%v", err)
	}

	// What is written is the text, and a Date that the form cannot write is an error.
	out, err := json.Marshal(struct{ D datetime.Date }{a})
	if err != nil || string(out) != `{"D":"2026-01-01"}` {
		t.Errorf("%s, %v", out, err)
	}
	wide, _ := datetime.NewDate(10000, 1, 1)
	if _, err := json.Marshal(struct{ D datetime.Date }{wide}); err == nil {
		t.Error("a year of 10000 is written")
	}
}

// The host's types in encoding/json/v2: a time.Duration has no default representation and is
// refused both ways, so that a caller keeps a string; a time.Time is read by time.Parse and
// takes ten digits of fraction and refuses "t" and "z", as v1's does.
func TestJSONV2OfTheHostsTypes(t *testing.T) {
	_, err := json.Marshal(struct{ D time.Duration }{90 * time.Minute})
	if err == nil || !strings.Contains(err.Error(), "no default representation") {
		t.Errorf("a time.Duration is written: %v", err)
	}
	var d struct{ D time.Duration }
	for _, in := range []string{`{"D":5400000000000}`, `{"D":"PT1H"}`, `{"D":"1h30m"}`} {
		err := json.Unmarshal([]byte(in), &d)
		if err == nil || !strings.Contains(err.Error(), "no default representation") || d.D != 0 {
			t.Errorf("%s: %v, %v", in, d.D, err)
		}
	}
	var v struct{ T time.Time }
	if err := json.Unmarshal([]byte(`{"T":"2026-01-01T00:00:00.1234567890Z"}`), &v); err != nil || v.T.Nanosecond() != 123456789 {
		t.Errorf("a fraction of ten digits: %v, %v", v.T, err)
	}
	for _, in := range []string{`{"T":"2026-01-01t00:00:00Z"}`, `{"T":"2026-01-01T00:00:00z"}`, `{"T":"2026-01-01T00:00:60Z"}`} {
		var w struct{ T time.Time }
		if err := json.Unmarshal([]byte(in), &w); err == nil {
			t.Errorf("%s is read: %v", in, w.T)
		}
	}
	// -00:00 is read, and the mark is not kept.
	var u struct{ T time.Time }
	if err := json.Unmarshal([]byte(`{"T":"2026-01-01T00:00:00-00:00"}`), &u); err != nil || u.T.Location() == datetime.UnknownOffset() {
		t.Errorf("-00:00: %v, %v", u.T.Location(), err)
	}
}
