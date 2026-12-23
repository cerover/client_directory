// Package stories trae las historias de usuario del directorio de pacientes (H-PATIENT-<NN>) y lo que las historias
// de otros dominios necesitan de él, hecho por su propia pantalla. Corre con webtyp.com/apptest.
package stories

import (
	clientdirectory "github.com/cerover/client_directory"
	"github.com/cerover/client_directory/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/actionbutton"
	"webtyp.com/components/drive/selectsearch"
	ss "webtyp.com/components/selectsearch"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva o cierra la abierta.
const crudToggle = "cv-crudtoggle"

// Given es lo que las historias de client_directory necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin func(ses *apptest.Session)
}

// All son las historias de usuario del directorio de pacientes.
var All = apptest.Stories[Given]{
	CreatePatientValidatesRUT,
	FindPatientByNameAndRUT,
}

// AddPatient agrega un paciente con su RUT y su nombre en «Pacientes» y cierra la ficha al terminar.
func AddPatient(ses *apptest.Session, rut, name string) {
	ses.OpenScreen(ui.ID)
	ses.FindButton(crudToggle).Click()
	ses.FindButton(crudToggle).ExpectState(widget.Open)
	ses.FillField(clientdirectory.Client_.Rut, rut)
	ses.FillField(clientdirectory.Client_.Name, name)
	ses.ExpectPageText(name)
	ses.FindButton(crudToggle).Click()
}

// FillNewPatientInStep busca un RUT inexistente en el paso «Paciente» de la reserva, registra al paciente nuevo y avanza.
func FillNewPatientInStep(ses *apptest.Session, rut, name, phone, email string) {
	selectsearch.Drive(ses, ui.TextSearchPatient).Search(rut)
	ses.Find(ss.ClsSsCreate).Click()
	ses.FillField(clientdirectory.Client_.Name, name)
	ses.Find(actionbutton.NameActionButton.Class(actionbutton.PartPrimary)).WithText(lang.Translate("Done").String()).Click()
	ses.ExpectPageText(name)
}

// PickExistingPatientInStep busca un paciente existente por RUT en el paso «Paciente» de la reserva y avanza.
func PickExistingPatientInStep(ses *apptest.Session, rut, name string) {
	selectsearch.Drive(ses, ui.TextSearchPatient).Search(rut)
	ses.ExpectPageText(name)
}
