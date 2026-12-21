# Plan: Mejora de búsqueda y registro de pacientes en `PatientStep`

## Problemas detectados
1. **Formulario inline sin formato (`registerForm`)**: cuando `search()` devuelve 0 resultados, `PatientStep` inserta un formulario HTML sin estilos en `s.result` en lugar de usar el formulario oficial de `client_directory` (`OpenForm` / `PatientStepCreatable`).
2. **Se abre registro al buscar por nombre**: si un usuario busca por nombre y no hay coincidencias (ej. `"marcos de la parra"`), no debe saltar un formulario de registro; el registro rápido aplica solo al buscar por **RUT** válido.
3. **Falta feedback de resultados**: el usuario no ve cuántos pacientes se encontraron ni un mensaje claro cuando no hay coincidencias.
4. **Estado residual al limpiar**: al cerrar o limpiar la búsqueda, `s.result` puede quedar visible si no se limpia explícitamente.

---

## Cambios propuestos

### 1. Conectar `PatientStepCreatable` con el módulo oficial `client_directory`
- Archivo: `veltylabs/modules/client_directory/ui/step.go`
- Implementar `SetOnCreate(fn func(term string))` en `PatientStep` para cumplir `appointment_booking/ui.PatientStepCreatable`.
- Eliminar `registerForm()` y `register()` inline de `step.go`.

### 2. Diferenciar búsqueda por RUT vs búsqueda por nombre
- Archivo: `veltylabs/modules/client_directory/ui/step.go`
- En `search()`:
  - Si `input.NormalizeRUT(doc)` es válido (`err == nil`):
    - Si hay coincidencia exacta de RUT, seleccionar de inmediato (`s.pick(*p)`).
    - Si `len(found) == 0`, habilitar la acción de crear (`onCreate(want)`) para abrir el formulario oficial de `client_directory` (ya conectado por `DeskView` vía `OpenForm("client_directory", ...)`).
  - Si es búsqueda por **nombre** (`input.NormalizeRUT(doc)` falla):
    - Nunca abrir ni ofrecer formulario de registro.
    - Si `len(found) == 0`, mostrar mensaje claro en el dropdown / estado (`"Sin resultados para …"`).

### 3. Feedback de cantidad de resultados y limpieza
- Archivos: `webtyp/components/selectsearch/selectsearch.go`, `veltylabs/modules/client_directory/ui/step.go`
- Mostrar cuántos pacientes se encontraron al abrir el dropdown o en un estado accesible (ej. `"N pacientes"` / `"Sin resultados"`).
- Al limpiar el campo (`term == ""` o `Reset()` / `Clear()`), limpiar `s.result`, `s.errMsg` y `s.lastFound`.

### 4. Tests y verificación obligatoria
- Agregar tests unitarios en `client_directory/ui` y `selectsearch`:
  - Búsqueda por nombre con 0 resultados: no dispara `onCreate` y muestra estado vacío.
  - Búsqueda por RUT válido con 0 resultados: ofrece/dispara `onCreate` con el RUT normalizado.
  - Limpieza (`Clear` / `Reset`): limpia resultados y mensajes previos.
- Ejecutar `gotest ./...` en `webtyp/components` y `veltylabs/modules/client_directory` hasta que `race`, `tests` y `wasm` pasen en verde.

---

## Preguntas para confirmar antes de ejecutar
1. Cuando no se encuentra un **RUT** válido, ¿prefieres que aparezca el botón `"+ Añadir <RUT>"` dentro del dropdown para que el usuario confirme con 1 clic, o que abra el formulario de `client_directory` automáticamente? (Recomendado: botón `"+ Añadir <RUT>"` en el dropdown para evitar abrir pantallas por un error de tipeo en el RUT).
2. ¿Dónde prefieres ver el conteo de resultados (`"130 pacientes"` / `"Sin resultados"`): como una línea de encabezado sutil dentro del propio dropdown de `SelectSearch`, o debajo del buscador? (Recomendado: dentro del dropdown para no empujar el layout).
