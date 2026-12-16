package ui

import (
	clientdirectory "github.com/veltylabs/client_directory"
	"github.com/veltylabs/client_directory/kinds"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const descPatients lang.Text = "Patient directory: personal data, contact information and identification."

// Options configura el comportamiento inicial de las pantallas de pacientes.
// Su valor cero deja IsActive en false (cerrado por defecto).
//
// Ejemplo: ui.ScreensWith(d, ui.Options{ActiveByDefault: true})
type Options struct {
	ActiveByDefault bool
}

// Screens declara las pantallas que este módulo ofrece al menú de la app, con el paciente nuevo inactivo por defecto.
func Screens(d view.BrowserDeps) []view.Screen {
	return ScreensWith(d, Options{})
}

// ScreensWith declara las pantallas que este módulo ofrece al menú de la app con las opciones dadas.
// Los países los decide la app (view.BrowserDeps.Countries): cuáles salen primero y cuál es la de por defecto; de ella
// sale el tipo de documento con que parte un paciente nuevo (kinds.InitialDocument).
func ScreensWith(d view.BrowserDeps, opt Options) []view.Screen {
	caller, countries := d.Caller, d.Countries
	return []view.Screen{
		{
			ID:         ID,
			Label:      Label,
			Icon:       ID,
			Permission: model.ResourceOf(&clientdirectory.ClientModel),
			Presenter: clientdirectory.NewView(caller,
				view.WithDescription(descPatients),
				view.WithNewRecord(func() view.Record {
					return &clientdirectory.Client{DocumentType: kinds.InitialDocument(countries), IsActive: opt.ActiveByDefault}
				}),
				view.WithOptions("document_country", countries.Options()...),
				view.WithOptions("phone", countries.PrefixOptions()...),
			),
		},
	}
}
