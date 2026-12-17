package clientdirectory

import (
	"webtyp.com/dbsync"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// SyncTables son las tablas de este módulo que un equipo guarda sin conexión (las mismas de SyncRules); se copian de
// nuevo cada día (browser.Module.Daily): los pacientes de ayer salen del equipo.
// Ejemplo: browser.Module{Offline: …, Daily: clientdirectory.SyncTables}
var SyncTables = []func() model.Model{func() model.Model { return &Client{} }}

// SyncRules dice qué baja al equipo de cada persona (D22): los pacientes que patients le entrega (la agenda de hoy), solo
// con id, RUT, nombre y fecha de nacimiento.
// Ejemplo: clientdirectory.SyncRules(agendaDeHoy)
func SyncRules(patients PatientsOfUser) []dbsync.Rule {
	return []dbsync.Rule{{
		Model:    SyncTables[0],
		Resource: model.Resource(ClientModel.Name),
		Scope: func(userID string) ([]storage.Condition, error) {
			ids, err := patients.PatientsOf(userID)
			if err != nil {
				return nil, err
			}
			if len(ids) == 0 {
				return []storage.Condition{storage.Eq(Client_.Id, "")}, nil // ningún paciente: ninguna fila tiene id vacío
			}
			vals := make([]any, len(ids))
			for i, id := range ids {
				vals[i] = id
			}
			return []storage.Condition{storage.In(Client_.Id, vals)}, nil
		},
		Fields: func(string) ([]string, error) {
			return []string{Client_.Id, Client_.TenantId, Client_.Rut, Client_.Name, Client_.Birthdate}, nil
		},
	}}
}
