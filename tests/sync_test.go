package tests

import (
	"testing"

	clientdirectory "github.com/veltylabs/client_directory"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
)

type patientsOf []string

func (p patientsOf) PatientsOf(string) ([]string, error) { return p, nil }

// El equipo recibe solo los pacientes de la agenda de hoy; sin agenda, ninguno (D22).
func TestSync_PatientsAreOnlyTodaysAgenda(t *testing.T) {
	db := orm.New(mem.New())
	for _, c := range []*clientdirectory.Client{
		{Id: "p1", TenantId: "t1", Rut: "11222333-9", Name: "Camila Soto"},
		{Id: "p2", TenantId: "t1", Rut: "22222222-2", Name: "Pedro Lagos"},
	} {
		if err := db.Create(c); err != nil {
			t.Fatal(err)
		}
	}
	read := func(p patientsOf) []string {
		t.Helper()
		conds, err := clientdirectory.SyncRules(p)[0].Scope("u1")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		err = orm.GlobalStore(db, nil).ReadAll(clientdirectory.SyncTables[0], crud.Query{Conditions: conds},
			func(m model.Model) { got = append(got, m.(*clientdirectory.Client).Id) })
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := read(patientsOf{"p1"}); len(got) != 1 || got[0] != "p1" {
		t.Fatalf("with p1 in today's agenda the device gets %v, want only p1", got)
	}
	if got := read(patientsOf{}); len(got) != 0 {
		t.Fatalf("with no agenda the device gets %v, want none", got)
	}
}
