// Root-level test (justified): exercises search and create (PatientStep, unexported) — the search runs when the person
// presses Enter in the browser field, and a native test cannot press keys; the outcome is read from what the screen shows.
package ui

import (
	"strings"
	"testing"

	clientdirectory "github.com/cerover/client_directory"
	"webtyp.com/country"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/input"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

type stepIDs struct{ n int }

func (g *stepIDs) NewID() string { g.n++; return "p" + fmt.Convert(g.n).String() }

// newSearchStep mounts the step over the real module with one patient, «Ana Pérez», RUT 11.111.111-1.
func newSearchStep(t *testing.T) *PatientStep {
	t.Helper()
	ids := &stepIDs{}
	countries := country.Catalog{Default: "CL"}
	m, err := clientdirectory.New(orm.New(mem.New()), clientdirectory.Deps{
		Countries: countries, ValidateRUT: input.NormalizeRUT, TenantID: "t1", IDs: ids,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.CreatePatient("t1", "ana", "11.111.111-1", "Ana Pérez", "", ""); err != nil {
		t.Fatal(err)
	}
	s := NewPatientStep(view.BrowserDeps{Caller: crud.LoopbackActingAs(nil, "u1", m), IDs: ids, Countries: countries})
	s.Render(func(string, string) {})
	return s
}

// typeAndSearch is what Enter does in the field: the term as written, then the search.
func (s *PatientStep) typeAndSearch(term string) {
	s.document.Set(term)
	s.search()
}

func TestPatientStep_NameWithoutResultsNeverOffersCreate(t *testing.T) {
	s := newSearchStep(t)
	s.typeAndSearch("Zoila")
	if s.sel.OnCreate != nil || len(s.result.Get()) != 0 {
		t.Fatal("a name search with no results offered the create form")
	}
}

func TestPatientStep_UnknownValidRUTOffersCreateWithTheNormalizedRUT(t *testing.T) {
	s := newSearchStep(t)
	var module string
	var start []fmt.KeyValue
	s.SetOnCreate(func(m string, st []fmt.KeyValue) { module, start = m, st })
	s.typeAndSearch("12.345.678-5")
	if s.sel.OnCreate == nil {
		t.Fatal("a valid RUT with no patient did not offer «+ Add»")
	}
	s.sel.OnCreate("12.345.678-5") // the person touches «+ Add»
	want, _ := input.NormalizeRUT("12.345.678-5")
	if module != clientdirectory.Definition.Name || len(start) != 1 || start[0].Key != clientdirectory.Client_.Rut || start[0].Value != want {
		t.Fatalf("create asks for this module's form with the normalized RUT in its field, got %q %v (want RUT %q)", module, start, want)
	}
}

// Without someone who opens the official form there is no create: the step never draws a form of its own (D96).
func TestPatientStep_WithoutAHostFormThereIsNoCreate(t *testing.T) {
	s := newSearchStep(t)
	s.typeAndSearch("12.345.678-5")
	if s.sel.OnCreate != nil {
		t.Fatal("«+ Add» was offered with nobody to open the form")
	}
}

func TestPatientStep_ClearingRemovesResultAndStatus(t *testing.T) {
	s := newSearchStep(t)
	s.SetOnCreate(func(string, []fmt.KeyValue) {})
	s.typeAndSearch("12.345.678-5")
	if s.sel.OnCreate == nil {
		t.Fatal("a valid RUT with no patient did not offer «+ Add»")
	}
	s.Reset()
	if len(s.result.Get()) != 0 || s.sel.OnCreate != nil {
		t.Fatal("Reset left the last search on screen")
	}
}

// The screen that uses the step shows the chosen patient's age next to the name; it asks the step, which knows the
// birth date. Without a birth date there is no age, never «0 years».
func TestPatientStep_DetailIsTheAgeOfThePatient(t *testing.T) {
	ids := &stepIDs{}
	countries := country.Catalog{Default: "CL"}
	m, err := clientdirectory.New(orm.New(mem.New()), clientdirectory.Deps{
		Countries: countries, ValidateRUT: input.NormalizeRUT, TenantID: "t1", IDs: ids,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ImportPatient(clientdirectory.Client{Id: "wilma", Rut: "12345678-5", Name: "Wilma", Birthdate: "1960-03-15", IsActive: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.CreatePatient("t1", "ana", "11.111.111-1", "Ana Pérez", "", ""); err != nil {
		t.Fatal(err)
	}
	s := NewPatientStep(view.BrowserDeps{Caller: crud.LoopbackActingAs(nil, "u1", m), IDs: ids, Countries: countries})

	var got string
	s.Detail("wilma", func(d string) { got = d })
	if !strings.HasSuffix(got, " years") || strings.HasPrefix(got, "0") || got == " years" {
		t.Errorf("Detail(wilma) = %q, want her age in years", got)
	}
	got = "unset"
	s.Detail("ana", func(d string) { got = d })
	if got != "" {
		t.Errorf("Detail(ana) without birth date = %q, want empty", got)
	}
}
