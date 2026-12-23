package stories

import (
	clientdirectory "github.com/cerover/client_directory"
	"github.com/cerover/client_directory/ui"
	"webtyp.com/apptest"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const (
	patientBadRUT = "12345678-0"
	patientRUT1   = "12345678-5"
	patientName1  = "María Paz González"
	patientRUT2   = "11222333-9"
	patientName2  = "Carlos Alberto Muñoz"
)

// CreatePatientValidatesRUT: un paciente con RUT válido se crea; un RUT inválido o repetido se rechaza con su mensaje.
var CreatePatientValidatesRUT = apptest.Story[Given]{
	ID:   "H-PATIENT-01",
	Says: "Paciente con RUT válido se crea; RUT inválido o repetido se rechaza con su mensaje",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		admin.OpenScreen(ui.ID)
		admin.FindButton(crudToggle).Click()
		admin.FindButton(crudToggle).ExpectState(widget.Open)

		// RUT inválido: se rechaza con su mensaje de error.
		admin.FillField(clientdirectory.Client_.Rut, patientBadRUT)
		admin.FillField(clientdirectory.Client_.Name, patientName1)
		admin.ExpectPageText(lang.Translate("Could not save").String())

		// Corrige el RUT a uno válido: el paciente se crea y aparece en la lista.
		admin.FindButton(crudToggle).Click()
		admin.FindButton(crudToggle).Click()
		admin.FindButton(crudToggle).ExpectState(widget.Open)
		admin.FillField(clientdirectory.Client_.Rut, patientRUT1)
		admin.FillField(clientdirectory.Client_.Name, patientName1)
		admin.ExpectPageText(patientName1)
		admin.Find(widget.NameField.Class(widget.PartCheckOption)).WithText(lang.Translate("Active patient").String()).ExpectState(widget.Selected)

		// Segundo paciente con el mismo RUT: se rechaza por repetido.
		admin.FindButton(crudToggle).Click()
		admin.FindButton(crudToggle).Click()
		admin.FindButton(crudToggle).ExpectState(widget.Open)
		admin.FillField(clientdirectory.Client_.Rut, patientRUT1)
		admin.FillField(clientdirectory.Client_.Name, "Otra Persona")
		admin.ExpectPageText(lang.Translate(string(clientdirectory.ErrRutAlreadyExists)).String())
	},
}
