# Recorrido de Chuli App v3.1 Corte 2 (Entornos) en repositorio real

Registro de verificación de [`TASK-010`](../../odd/tasks/chuli-app-v3.1-entornos.md) contra un repositorio real en GitHub con `gh`, GitHub Actions, GitHub Environments, Branch Rulesets y la aplicación compilada en WebView2.

- **Repositorio de prueba:** `https://github.com/AlejoPalavecino/chuli-app-entornos-demo` (público, temporal)
- **Fecha:** `2026-12-11`
- **Especificación verificada:** [Chuli App v3.1 · Corte 2 · Entornos](chuli-app-v3.1-entornos.md) (`REQ-002`, `REQ-003`, `REQ-004`, `REQ-005`, `REQ-006`, `REQ-007`, `REQ-008`)

---

## 1. Configuración real del repositorio de prueba

- **Ramas:** `develop` (`dev`), `release` (`preprod`) y `main` (`prod`).
- **Trazabilidad mínima:** `docs/product/epics/EP-001.md`, `docs/product/stories/US-001.md` (`demo#REQ-001`, `demo#REQ-002`, `demo#REQ-003`), `docs/specs/demo.md` y `odd/tasks/demo.md` (`Trace mode: requirements-v1`, `Evidence mode: candidate-v1`, tareas `TASK-001`..`TASK-004`).
- **Workflows:**
  - `.github/workflows/ci.yml`: corre `go test ./...` en el job `test` para `pull_request` y `push`.
  - `.github/workflows/deploy.yml`: despliega en `push` a `main` sobre el GitHub Environment `production`.
- **GitHub Environment real (`production`, id `76196431`):** regla de protección `wait_timer: 1` (1 minuto de espera antes de ejecutar el deploy).
- **Branch Ruleset real (`proteger-promocion`, ruleset id `29286011`):** activo sobre `refs/heads/main` y `refs/heads/release` con `pull_request` (`required_approving_review_count: 1`) y `required_status_checks` (`context: "test"`), más `bypass_actors` del rol administrador para permitir los merges automatizados tras aprobar CI. La rama `develop` se dejó sin ruleset adrede para comprobar el aviso de `REQ-005`.
- **Archivo `.chuli/environments.json`:**

```json
{
  "version": 1,
  "stages": [
    { "name": "dev", "branch": "develop" },
    { "name": "preprod", "branch": "release" },
    { "name": "prod", "deployment": "production", "branch": "main" }
  ]
}
```

---

## 2. Progresión real de niveles (`REQ-006`)

Se ejecutó `BuildLevels` con `gh` real tras cada hito sobre el clon del repositorio:

| Paso | Estado del repositorio | Nivel devuelto | Pasos | Próximo paso propuesto por la app |
| --- | --- | --- | --- | --- |
| Nivel 0 | Solo código Go y cadena de trazabilidad en `main` | `0` | 1: `missing`, 2: `missing`, 3: `missing` | `.github/workflows/ci.yml` con `go test ./...` |
| Nivel 1 | Con `ci.yml` y `deploy.yml` en `main` | `1` | 1: `met`, 2: `missing`, 3: `missing` | `ruleset.json` (`context: "test"`) + `gh api --method POST repos/AlejoPalavecino/chuli-app-entornos-demo/rulesets --input ruleset.json` |
| Nivel 2 | Con `develop`, `release`, Environment `production` (`wait_timer: 1`) y ruleset `proteger-promocion` | `2` | 1: `met`, 2: `met`, 3: `missing` | `.chuli/environments.json` detectando `develop` (`dev`), `release` (`staging`) y `production` (`prod`). Comprobado también visualmente en la pestaña **Entornos** de la app compilada. |
| Nivel 3 | Con `.chuli/environments.json` en `main`/`develop`/`release` y deployment exitoso `8473380960` en `production` | `3` | 1: `met`, 2: `met`, 3: `met` | `null` (escalera completa); `Pipeline` muestra `dev`, `preprod` y `prod` con `checked: true` y aviso `rama-sin-reglas` en `dev`. |

---

## 3. Hallazgo real encontrado y corregido durante el recorrido

Al correr `BuildEnvironmentsView` contra el ruleset real de GitHub antes de completar el recorrido, apareció un defecto que no se reproducía con el simulador de pruebas:

- **Síntoma:** en las ramas `main` y `release` (protegidas únicamente por Branch Ruleset, sin protección clásica), la puerta `rules` de `#4`, `#5` y `#6` quedaba en `unchecked` con el mensaje `"la protección clásica de «...» solo deja leer sus revisiones requeridas a un administrador"`, aunque `StageRules` ya había leído las reglas del ruleset.
- **Causa real comprobada con `gh api`:** GitHub responde `"protected": true` con `"protection": {"enabled": false}` en `GET /branches/<branch>` y HTTP `404` `{"message":"Branch not protected"}` en `/branches/<branch>/protection/required_pull_request_reviews` cuando solo hay rulesets activos (`StageRules` solo exceptuaba `"not enabled"` y no inspeccionaba `protection.enabled`).
- **Corrección (TDD):** se agregaron casos `ruleset-only` y `ruleset-legacy-resp` en [github_test.go](../../internal/app/github_test.go) (RED → GREEN) y se actualizó `StageRules` en [github.go](../../internal/app/github.go) para decodificar `Protection.Enabled *bool` y tratar `"Branch not protected"` como ausencia de protección clásica. Se recompilaron el binario de prueba y la aplicación, y en la re-ejecución sobre el repo real las puertas pasaron a `pending` con el detalle real sin falsos `unchecked`.

---

## 4. PRs ejercitados, puertas reales, hotfix y drift

| PR | Origen → Destino | Método y directiva | Vinculación | Etapa observada | Puertas observadas hacia siguiente etapa |
| --- | --- | --- | --- | --- | --- |
| `#1` | `feat/task-1` → `develop` | `--merge` | `demo#TASK-001`, `demo#REQ-001` | `prod` | Última etapa |
| `#2` | `develop` → `release` | `--merge`, `Promoción: #1` | — | `prod` | Última etapa |
| `#3` | `release` → `main` | `--merge`, `Promoción: #2` | — | `prod` | Última etapa (deployment `8473480320`) |
| `#4` | `feat/task-2` → `develop` | `--merge` | `demo#TASK-002`, `demo#REQ-002` | `preprod` (vía `#5`) | `CI: cumplida`, `Evidencia: cumplida`, `Reglas: pendiente` (`1 revisión aprobada`, `check «test»`, `espera de 1 min`) |
| `#5` | `develop` → `release` | `--squash`, `Promoción: #4` | — | `preprod` | `CI: cumplida`, `Evidencia: sin comprobar`, `Reglas: pendiente` (`1 revisión aprobada`, `check «test»`, `espera de 1 min`) |
| `#6` | `feat/task-3` → `develop` | `--merge` | `demo#TASK-003`, `demo#REQ-003` | `dev` | `CI: cumplida`, `Evidencia: pendiente` (`demo#TASK-003: none`), `Reglas: pendiente` (`1 revisión aprobada`, `check «test»`) |
| `#7` | `hotfix/prod-fix` → `main` | `--merge`, `Hotfix: prod — Respuesta inconsistente en demo de producción` | `demo#TASK-004`, `demo#REQ-001` | `prod` → `dev`/`preprod`/`prod` tras `#8` y `#9` | Última etapa (deployment `8473569503`) |
| `#8` | `main` → `release` | `--merge`, `Back-merge: #7` (ancestría) | — | `preprod` | Cierra hueco `hotfix-sin-back-merge` en `preprod` |
| `#9` | `backmerge/hotfix-7-dev` → `develop` | `--merge` sobre cherry-pick, `Back-merge: #7` (sin ancestría de `main`) | — | `dev` | Cierra hueco `hotfix-sin-back-merge` en `dev` |

### Ciclo del hotfix `#7` y back-merge (`REQ-004`)

1. **Antes de los back-merges (`probe-hotfix-pending.json` y UI real):** `#7` figuraba en `prod` con etiqueta `hotfix en prod: Respuesta inconsistente en demo de producción` y el panel **Huecos** mostraba `Huecos (3)`: dos bloques `hotfix-sin-back-merge` para `dev` y `preprod` con botón **Copiar** de la tarea TTP, más el aviso de `develop` sin reglas.
2. **Después de `#8` y `#9` (`probe-hotfix-resolved.json` y UI real):** `#7` pasó a estar `present` en `dev`, `preprod` y `prod` (probando tanto resolución por ancestría en `release` como por directiva `Back-merge: #7` sobre *cherry-pick* en `develop`). Los huecos de hotfix bajaron a `0`, quedando solo el aviso de `develop` (`Huecos (1)`).

### Drift provocado (`REQ-005`)

Se editó temporalmente `.chuli/environments.json` en el clon local sin commitear, agregando una etapa `qa` (`branch: "rama-inexistente"`) y una etapa `dr` (`deployment: "env-inexistente"`):

- Las etapas reales (`dev`, `preprod`, `prod`) conservaron sus commits, PRs y puertas operativas.
- La sonda y la pestaña **Entornos** informaron en **Huecos (5)** los problemas exactos: `rama-inexistente` (`la rama «rama-inexistente» de la etapa «qa» no existe en el remoto origin`), `environment-inexistente` (`el Environment «env-inexistente» de la etapa «dr» no existe en GitHub`), sus dos columnas en `sin comprobar`, más el aviso de `develop`.
- Al restaurar `.chuli/environments.json` con `git checkout`, `git status --short` del clon quedó vacío.

---

## 5. Checklist por requisito

| Requisito | Resultado | Evidencia observada en repo real y app |
| --- | --- | --- |
| `REQ-002` | Cumplido | `#1` y `#7` en `prod`, `#4` (por `Promoción: #4` tras *squash* en `#5`) y `#5` en `preprod`, `#6` en `dev`. |
| `REQ-003` | Cumplido | Tarjeta `#4` expandida muestra `CI: cumplida`, `Evidencia: cumplida` y `Reglas: pendiente` (`1 revisión aprobada`, `check «test»`, `espera de 1 min`); `#6` muestra `Evidencia: pendiente` (`demo#TASK-003: none`) y `Reglas: pendiente` (`1 revisión aprobada`, `check «test»`). |
| `REQ-004` | Cumplido | `#7` mostró motivo y 2 huecos copiables (`dev`, `preprod`) hasta `#8` (ancestría) y `#9` (cherry-pick + `Back-merge: #7`), tras lo cual `gaps` pasó a `[]`. |
| `REQ-005` | Cumplido | `develop` mostró aviso `rama-sin-reglas` sin bloquear el pipeline; la edición local temporal con `rama-inexistente` y `env-inexistente` mostró ambos problemas sin romper las etapas válidas. |
| `REQ-006` | Cumplido | `BuildLevels` recorrió `0 → 1 → 2 → 3` sobre `gh` real proponiendo en cada paso los archivos y comandos exactos hasta quedar sin `next`. |
| `REQ-007` | Cumplido | Revisadas en la app compilada (WebView2, ventana maximizada) la vista de Nivel 2, columnas y detalle expandido de puertas en **Entornos**, panel de huecos antes y después de back-merges, vista de *drift* y árbol filtrado en **Trazabilidad** (`US-001` en `etapa: dev`, `#1` y `#7` en `etapa: prod` con el motivo del hotfix, `#4` en `etapa: preprod` y `#6` en `etapa: dev`). |
| `REQ-008` | Cumplido | Ninguna ejecución de la sonda ni de `chuli-app.exe` modificó archivos ni referencias de Git en el clon; tras restaurar el `.chuli/environments.json` temporal de la prueba de *drift*, `git status --short` quedó vacío. |

---

## 6. Límites conocidos del recorrido

- En un repositorio personal de un único usuario, GitHub no permite auto-aprobar PRs propios; los merges se completaron con bypass de administrador del ruleset una vez que el check `test` finalizó en `SUCCESS`.
- El `wait_timer` del Environment `production` se configuró en `1` minuto para poder esperar deployments reales dentro de la sesión; el caso con revisores obligatorios de Environment quedó cubierto con pruebas automatizadas sobre respuestas simuladas en [github_test.go](../../internal/app/github_test.go).
- Los cuerpos de los PRs de promoción `#2`, `#3` y `#5` salieron inicialmente con texto extra del script auxiliar que los creó y se limpiaron con `gh pr edit` para dejar solo `Promoción: #N`; asimismo, `Evidence mode: candidate-v1` se activó en `odd/tasks/demo.md` luego de los primeros merges para verificar el contraste entre evidencia vigente (`#4`) y pendiente (`#6`).
