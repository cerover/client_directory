package ui

import (
	clientdirectory "github.com/cerover/client_directory"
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
	TextSearchPatient lang.Text = "Search patient: 12.345.678-9 or name"
	textYears         lang.Text = "years"
	textPatientsFound lang.Text = "patients found"
	textNoResultsFor  lang.Text = "No results for"
)

// PatientStep es el paso «paciente» de una pantalla de otro módulo (p. ej. la reserva de mesón): el personal escribe
// el documento, ve la ficha encontrada o registra al paciente, y la elige. Quien lo usa lo recibe como una interfaz
// mínima suya (`Render(choose)` y `Reset()`); este módulo no importa a nadie.
//
// Ejemplo: step := ui.NewPatientStep(d); el = step.Render(func(id, name string) { /* avanzar */ })
type PatientStep struct {
	caller router.Caller

	document  *SignalString
	errMsg    *SignalString
	result    *SignalNodes
	choose    func(id, name string)
	sel       *selectsearch.SelectSearch
	lastFound clientdirectory.ClientList
	onCreate  func(module string, start []fmt.KeyValue) // quien usa el paso abre el alta oficial; nil = sin alta
}

// SetOnCreate entrega a quien usa el paso el alta de un paciente nuevo: cuando se buscó un RUT válido que no está
// registrado y se tocó «+ Añadir», se llama con este módulo y el RUT ya normalizado en su campo, lo que pide
// view.BrowserDeps.OpenForm para abrir el formulario de «Pacientes» (ARCHITECTURE D96). Sin él, el paso no ofrece alta.
//
// Ejemplo: step.SetOnCreate(func(module string, start []fmt.KeyValue) { host.show(d.OpenForm(module, start, picked, closed)) })
func (s *PatientStep) SetOnCreate(fn func(module string, start []fmt.KeyValue)) { s.onCreate = fn }

// NewPatientStep arma el paso con la conexión que la app entrega a las pantallas.
func NewPatientStep(d view.BrowserDeps) *PatientStep {
	return &PatientStep{caller: d.Caller, document: NewString(""), errMsg: NewString(""), result: NewNodes()}
}

// Render devuelve el paso; choose se llama con el id y el nombre del paciente elegido.
func (s *PatientStep) Render(choose func(id, name string)) *Element {
	s.choose = choose
	s.result = NewNodes()
	sel := &selectsearch.SelectSearch{
		Placeholder: TextSearchPatient,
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
		if term == "" { // limpiar el campo borra el resultado y el mensaje; no busca a todos
			s.clearResult()
			return
		}
		if s.isFoundID(term) { // selectsearch avisa también al elegir, con el id: ya se eligió, no hay nada que buscar
			return
		}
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
	s.clearResult()
	s.document.Set("")
	if s.sel != nil {
		s.sel.Clear()
	}
}

// clearResult borra lo que dejó la última búsqueda: el error, el formulario y la línea del conteo.
func (s *PatientStep) clearResult() {
	s.errMsg.Set("")
	s.result.Set(nil)
	if s.sel != nil {
		s.sel.OnCreate = nil
		s.sel.SetStatus("")
	}
}

func (s *PatientStep) operation(action model.Action) router.Operation {
	return router.Operation{Module: clientdirectory.ModelName, Entity: (&clientdirectory.Client{}).ModelName(), Action: action}
}

// search busca por lo escrito (documento o nombre): una coincidencia exacta de documento elige al paciente de
// inmediato, sin paso de confirmación (quien llama ya sabe qué hacer con él); por nombre se listan las fichas para
// elegir una (escribir a medias nunca elige solo). La línea de arriba del desplegable dice cuántos se encontraron o
// «Sin resultados para …»; solo un RUT válido sin ficha ofrece «+ Añadir», y el alta parte con ese RUT.
func (s *PatientStep) search() {
	s.clearResult()
	doc := s.document.Get()
	want := doc
	validRUT := false
	if normalized, err := input.NormalizeRUT(doc); err == nil {
		want, validRUT = normalized, true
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
		if s.sel == nil {
			return
		}
		if len(found) == 0 {
			s.sel.SetStatus(lang.Translate(textNoResultsFor).String() + " «" + doc + "»")
			if validRUT && s.onCreate != nil {
				s.sel.OnCreate = func(string) { s.create(want) }
			}
			s.sel.SetOptions(nil)
			return
		}
		count := fmt.Convert(len(found)).String()
		if len(found) >= crud.MaxPage { // la lectura corta en la página máxima: hay al menos esos, quizá más
			count += "+"
		}
		s.sel.SetStatus(count + " " + lang.Translate(textPatientsFound).String())
		s.showMatches(found)
	})
}

// create entrega a quien usa el paso el alta de un RUT válido sin ficha, con el RUT escrito en su campo.
func (s *PatientStep) create(rut string) {
	s.document.Set(rut)
	s.onCreate(clientdirectory.Definition.Name, []fmt.KeyValue{{Key: clientdirectory.Client_.Rut, Value: rut}})
}

// showMatches lista las fichas encontradas; tocar una la elige.
func (s *PatientStep) showMatches(found clientdirectory.ClientList) {
	s.lastFound = found
	if s.sel == nil {
		return
	}
	opts := make([]selectsearch.SsOption, 0, len(found))
	for _, p := range found {
		sub := input.FormatRUT(p.Rut)
		if ageText := ageOf(p.Birthdate); ageText != "" {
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

// Detail lee la ficha id y entrega lo que va junto al nombre del paciente elegido: su edad («45 años»), o "" cuando
// no tiene fecha de nacimiento o no se pudo leer. Quien usa el paso no conoce la fecha: la pide aquí.
//
// Ejemplo: step.Detail(patientID, func(detail string) { age.Set(detail) })
func (s *PatientStep) Detail(id string, done func(detail string)) {
	if id == "" {
		done("")
		return
	}
	var found clientdirectory.ClientList
	s.caller.Call(s.operation(model.Read), &crud.ReadArgs{ID: id, Limit: 1}, &found, func(err error) {
		for _, p := range found {
			if err == nil && p.Id == id {
				done(ageOf(p.Birthdate))
				return
			}
		}
		done("")
	})
}

// ageOf es la edad en años de quien nació en birthdate («45 años»); "" sin fecha.
func ageOf(birthdate string) string {
	today := time.FormatISO8601(time.NowUnix())
	if len(today) >= 10 {
		today = today[:10]
	}
	age := time.AgeYears(birthdate, today)
	if age <= 0 {
		return ""
	}
	return fmt.Convert(age).String() + " " + lang.Translate(textYears).String()
}

// isFoundID dice si term es el id de una ficha de la última lista, es decir, una elección y no algo escrito.
func (s *PatientStep) isFoundID(term string) bool {
	for _, p := range s.lastFound {
		if p.Id == term {
			return true
		}
	}
	return false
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
