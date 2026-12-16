package seed

import (
	clientdirectory "github.com/veltylabs/client_directory"
	"github.com/veltylabs/client_directory/migrate"
	"github.com/veltylabs/client_directory/ui"
	"webtyp.com/country"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/input"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

// demoCountries es lo que una app decide: Chile por defecto y los países de los pacientes de la demo primero.
var demoCountries = country.Catalog{Default: "CL", First: []string{"VE", "PE", "HT", "AR"}}

// Demo crea una demostración ejecutable del módulo patient_directory sobre mem db con datos semilla.
func Demo() (view.Demo, error) {
	db := orm.New(mem.New())
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	tenantID := "demo-tenant"
	mod, err := clientdirectory.New(db, clientdirectory.Deps{
		TenantID:    tenantID,
		IDs:         ids,
		ValidateRUT: input.NormalizeRUT,
		Countries:   demoCountries,
	})
	if err != nil {
		return view.Demo{}, err
	}
	if _, err := Load(mod, tenantID); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:     ui.Label,
		Timezone:  "America/Santiago",
		Countries: demoCountries,
		Cases:     []view.DemoCase{{ActingAs: "u1"}},
		Modules:   []crud.Module{mod},
		Migrations: []ddl.Step{
			{Name: clientdirectory.ModelName, Run: migrate.Migrate},
		},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d)
		},
	}, nil
}
