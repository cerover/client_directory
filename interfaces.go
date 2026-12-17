package clientdirectory

// PatientsOfUser entrega los pacientes que el equipo de una persona debe tener hoy (la app pasa la agenda de
// appointment_booking): las reglas de sincronía lo usan.
// Ejemplo: ids, err := p.PatientsOf("u1")
type PatientsOfUser interface {
	PatientsOf(userID string) ([]string, error)
}
