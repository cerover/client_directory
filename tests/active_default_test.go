package tests

import (
	"testing"

	clientdirectory "github.com/veltylabs/client_directory"
	"github.com/veltylabs/client_directory/ui"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/view"
)

func setupModuleWithActiveDefault(activeByDefault bool) (*clientdirectory.Module, error) {
	db := orm.New(mem.New())
	return clientdirectory.New(db, clientdirectory.Deps{
		Countries:       testCountries,
		ValidateRUT:     fakeValidateRUT,
		TenantID:        "test-tenant",
		IDs:             &testIDGen{},
		ActiveByDefault: activeByDefault,
	})
}

func readPatientByID(t *testing.T, m *clientdirectory.Module, id string) *clientdirectory.Client {
	t.Helper()
	caller := crud.LoopbackActingAs(nil, "u1", m)
	var list clientdirectory.ClientList
	var readErr error
	caller.Call(opOf(model.Read), &crud.ReadArgs{ID: id}, &list, func(e error) { readErr = e })
	if readErr != nil {
		t.Fatalf("Read(%s): %v", id, readErr)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 patient for %s, got %d", id, len(list))
	}
	return list[0]
}

func TestActiveDefault_ClosedByDefault(t *testing.T) {
	m, err := setupModuleWithActiveDefault(false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	id, err := m.CreatePatient("test-tenant", "p-closed", "12.345.678-5", "Ana", "+56911223344", "ana@correo.cl")
	if err != nil {
		t.Fatalf("CreatePatient: %v", err)
	}
	if got := readPatientByID(t, m, id); got.IsActive {
		t.Fatalf("expected IsActive == false with Deps zero value, got true")
	}

	screens := ui.Screens(view.BrowserDeps{Caller: view.NewRecords().Caller(&mockCaller{}), Countries: testCountries})
	rec, ok := screens[0].Presenter.NewRecord().(*clientdirectory.Client)
	if !ok {
		t.Fatalf("unexpected NewRecord type %T", screens[0].Presenter.NewRecord())
	}
	if rec.IsActive {
		t.Fatalf("expected ui.Screens NewRecord().IsActive == false, got true")
	}
}

func TestActiveDefault_EnabledByApp(t *testing.T) {
	m, err := setupModuleWithActiveDefault(true)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	id, err := m.CreatePatient("test-tenant", "p-active", "12.345.678-5", "Ana", "+56911223344", "ana@correo.cl")
	if err != nil {
		t.Fatalf("CreatePatient: %v", err)
	}
	if got := readPatientByID(t, m, id); !got.IsActive {
		t.Fatalf("expected IsActive == true with Deps{ActiveByDefault: true}, got false")
	}

	screens := ui.ScreensWith(view.BrowserDeps{Caller: view.NewRecords().Caller(&mockCaller{}), Countries: testCountries}, ui.Options{ActiveByDefault: true})
	rec, ok := screens[0].Presenter.NewRecord().(*clientdirectory.Client)
	if !ok {
		t.Fatalf("unexpected NewRecord type %T", screens[0].Presenter.NewRecord())
	}
	if !rec.IsActive {
		t.Fatalf("expected ui.ScreensWith NewRecord().IsActive == true, got false")
	}
}
