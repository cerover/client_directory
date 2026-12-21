package ui

import (
	clientdirectory "github.com/veltylabs/client_directory"
	"github.com/veltylabs/client_directory/kinds"
	"webtyp.com/components/selectsearch"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/fmt"
	h "webtyp.com/html"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
)

const (
	textSearchPatient lang.Text = "Search patient: 12.345.678-9 or name"
	textFullName      lang.Text = "Full name"
	textPhone         lang.Text = "Phone"
	textEmail         lang.Text = "Email"
	textRegisterNew   lang.Text = "Register patient"
	textYears         lang.Text = "years"
)

// PatientStep es el paso «paciente» de una pantalla de otro módulo (p. ej. la reserva de mesón): el personal escribe
// el documento, ve la ficha encontrada o registra al paciente, y la elige. Quien lo usa lo recibe como una interfaz
// mínima suya (`Render(choose)` y `Reset()`); este módulo no importa a nadie.
//
// Ejemplo: step := ui.NewPatientStep(d); el = step.Render(func(id, name string) { /* avanzar */ })
type PatientStep struct {
	caller          router.Caller
	ids             model.IDGenerator
	deps            view.BrowserDeps
	activeByDefault bool

	document, name, phone, email *SignalString
	errMsg                       *SignalString
	result                       *SignalNodes
	choose                       func(id, name string)
	sel                          *selectsearch.SelectSearch
	lastFound                    clientdirectory.ClientList
}

// NewPatientStep arma el paso con lo que la app entrega a las pantallas (conexión, ids, países).
// Si no se pasan Options, los pacientes nuevos nacen inactivos (cerrado por defecto).
func NewPatientStep(d view.BrowserDeps, opts ...Options) *PatientStep {
	activeByDefault := false
	if len(opts) > 0 {
		activeByDefault = opts[0].ActiveByDefault
	}
	return &PatientStep{
		caller: d.Caller, ids: d.IDs, deps: d, activeByDefault: activeByDefault,
		document: NewString(""), name: NewString(""), phone: NewString(""), email: NewString(""),
		errMsg: NewString(""), result: NewNodes(),
	}
}

// Render devuelve el paso; choose se llama con el id y el nombre del paciente elegido.
func (s *PatientStep) Render(choose func(id, name string)) *Element {
	s.choose = choose
	s.result = NewNodes()
	sel := &selectsearch.SelectSearch{
		Placeholder: textSearchPatient,
		Clearable:   true,
		SearchFirst: true,
		OnSelect: func(id, _ string) {
			s.choose(id, s.nameFor(id))
		},
	}
	s.sel = sel
	sel.Init(nil)
	sel.OnFilterChange(func(term string) {
		s.document.Set(term)
		s.search()
	})
	return h.Div().Child(
		h.P().Attr("role", "alert").BindText(s.errMsg),
		sel.Render(),
		h.Div().BindChildren(s.result),
	)
}

// Focus enfoca el buscador de pacientes si está montado.
func (s *PatientStep) Focus() {
	if s.sel != nil {
		s.sel.Focus()
	}
}

// Reset deja el paso limpio para una reserva nueva.
func (s *PatientStep) Reset() {
	s.errMsg.Set("")
	s.result.Set(nil)
	s.document.Set("")
	s.name.Set("")
	s.phone.Set("")
	s.email.Set("")
	if s.sel != nil {
		s.sel.Clear()
	}
}

func (s *PatientStep) operation(action model.Action) router.Operation {
	return router.Operation{Module: clientdirectory.ModelName, Entity: (&clientdirectory.Client{}).ModelName(), Action: action}
}

// search busca por lo escrito (documento o nombre): una coincidencia exacta de documento elige al paciente de
// inmediato, sin paso de confirmación (quien llama ya sabe qué hacer con él); por nombre se listan las fichas para
// elegir una (escribir a medias nunca elige solo) y ninguna ofrece registrar.
func (s *PatientStep) search() {
	s.errMsg.Set("")
	s.result.Set(nil)
	doc := s.document.Get()
	want := doc
	if normalized, err := input.NormalizeRUT(doc); err == nil {
		want = normalized
	}
	var found clientdirectory.ClientList
	s.caller.Call(s.operation(model.Read), &crud.ReadArgs{Search: doc, Limit: crud.MaxPage}, &found, func(err error) {
		if err != nil {
			s.errMsg.Set(err.Error())
			return
		}
		for _, p := range found {
			if p.Rut == want || p.Rut == doc {
				s.pick(*p)
				return
			}
		}
		if len(found) == 0 {
			if s.sel != nil {
				s.sel.SetOptions(nil)
			}
			s.result.Set([]*Element{s.registerForm()})
			return
		}
		s.showMatches(found)
	})
}

func (s *PatientStep) registerForm() *Element {
	return h.Div().Child(
		field(textFullName, "patient-name", "text", s.name),
		field(textPhone, "patient-phone", "tel", s.phone),
		field(textEmail, "patient-email", "email", s.email),
		button("patient-register", textRegisterNew, s.register),
	)
}

func (s *PatientStep) register() {
	s.errMsg.Set("")
	p := &clientdirectory.Client{
		Id: s.ids.NewID(), Rut: s.document.Get(), DocumentType: kinds.InitialDocument(s.deps.Countries),
		Name: s.name.Get(), Phone: s.phone.Get(), Email: s.email.Get(), IsActive: s.activeByDefault,
	}
	var saved clientdirectory.Client
	s.caller.Call(s.operation(model.Create), &crud.CreateArgs{Records: []model.Model{p}}, &saved, func(err error) {
		if err != nil {
			s.errMsg.Set(err.Error())
			return
		}
		s.pick(saved)
	})
}

// showMatches lista las fichas encontradas; tocar una la elige.
func (s *PatientStep) showMatches(found clientdirectory.ClientList) {
	s.lastFound = found
	if s.sel == nil {
		return
	}
	today := time.FormatISO8601(time.NowUnix())
	if len(today) >= 10 {
		today = today[:10]
	}
	opts := make([]selectsearch.SsOption, 0, len(found))
	for _, p := range found {
		sub := input.FormatRUT(p.Rut)
		if age := time.AgeYears(p.Birthdate, today); age > 0 {
			ageText := fmt.Convert(age).String() + " " + lang.Translate(textYears).String()
			if sub != "" {
				sub += " · " + ageText
			} else {
				sub = ageText
			}
		}
		opts = append(opts, selectsearch.SsOption{
			ID:       p.Id,
			Label:    input.FormatName(p.Name),
			Sublabel: sub,
		})
	}
	s.sel.SetOptions(opts)
}

func (s *PatientStep) nameFor(id string) string {
	for _, p := range s.lastFound {
		if p.Id == id {
			return p.Name
		}
	}
	return ""
}

// pick elige al paciente y deja el buscador limpio.
func (s *PatientStep) pick(p clientdirectory.Client) {
	s.result.Set(nil)
	s.choose(p.Id, p.Name)
}

func field(label lang.Text, name, kind string, value *SignalString) *Element {
	return h.Label().Text(lang.Translate(label).String()).Child(h.Input(kind).Attr("name", name).Bind(value))
}

func button(name string, label lang.Text, run func()) *Element {
	return h.Button().Attr("type", "button").Attr("name", name).Text(lang.Translate(label).String()).OnClick(func(Event) { run() })
}
