package stories

import (
	"github.com/veltylabs/client_directory/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/searchbar"
)

var clsSearchInput = searchbar.NameSearchBar.Class(searchbar.PartInput)

// FindPatientByNameAndRUT: en «Pacientes» (lista solo tras buscar) se encuentra un paciente por su nombre y por su RUT.
var FindPatientByNameAndRUT = apptest.Story[Given]{
	ID:   "H-PATIENT-02",
	Says: "Se encuentra un paciente por nombre y por RUT",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		AddPatient(admin, patientRUT1, patientName1)
		AddPatient(admin, patientRUT2, patientName2)

		// Nueva sesión limpia (la lista de pacientes abre vacía hasta que se busca).
		admin.OpenHome()
		admin.OpenScreen(ui.ID)

		admin.Find(clsSearchInput).Search("María Paz")
		admin.ExpectPageText(patientName1)

		admin.Find(clsSearchInput).Search(patientRUT2)
		admin.ExpectPageText(patientName2)
	},
}
