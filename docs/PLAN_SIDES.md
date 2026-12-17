---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de client_directory"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Flujo local-agents:** al pasar la verificación, anota el resultado en tu `webtyp/docs/EXEC_<nombre>.md` (nunca en el master). Commit solo cuando el planificador escriba `Revisado: commit`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>`, `gopush` ni `git push`.

# Eliminar etiquetas `wasm`/`!wasm` en `client_directory`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7).
Regla: skill `project-layout` («Sides: by folder and imports, never by tags»).

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `seed/demo.go` | `//go:build wasm` | Borrar etiqueta | Imports isomórficos; compila en ambos lados. |
| `ui/svg.go` | `//go:build !wasm` | Mover a `ui/buildassets/svg.go` y borrar `ui/svg.go` | Importa `webtyp.com/svg/sprite`; solo corre mientras `sitec` construye. |
| `stories/given.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_patient_01_create_rut.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_patient_02_search.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `tests/demo_test.go` | `//go:build wasm` | Mantener `//go:build wasm` | Llama a `demotest.EveryCase` (`webtyp.com/layout/app/demotest` importa `syscall/js`); `gotest` lo ejecuta en la pasada `wasm`. |

## Etapas

### Etapa 1 — Quitar etiquetas en `seed/` y `stories/`
1. Quitar `//go:build wasm` (y la línea en blanco siguiente) de `seed/demo.go`.
2. Quitar `//go:build !wasm` (y la línea en blanco siguiente) de `stories/given.go`, `stories/h_patient_01_create_rut.go` y `stories/h_patient_02_search.go`.

### Etapa 2 — Mover `ui/svg.go` a `ui/buildassets/svg.go`
1. Crear `ui/buildassets/svg.go` (`package buildassets`) importando `"github.com/veltylabs/client_directory/ui"`, `"webtyp.com/svg"` y `"webtyp.com/svg/sprite"`, con `func IconSvg() *sprite.Sprite` usando `ui.ID` y el `sprite.Path(...)` actual de `ui/svg.go`.
2. Borrar `ui/svg.go`.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌` (`vet ✅, style ✅, race ✅, tests ✅, wasm ✅, tests index ✅`).
