# 06 · Testing

Pulse tiene **84 tests de comportamiento** en `tests/feature/`, ejecutados con el runner estándar de Go.

## Cómo se monta un test

```go
client := tests.New(t)
user := client.Create(factories.User)
team := tests.Team(client, user, models.RoleOwner)

client.ActingAs(&user).Get("/app").AssertOK().AssertInertia("Incidents/Index")
```

`tests.New(t)` (en `tests/tests.go`) construye un `*laraveltest.Client`, que:

- Arranca una aplicación aislada con `bootstrap.Options()`.
- Aplica `laraveltest.Env(...)` con los overrides de testing:

| Variable | Valor en tests |
|---|---|
| `QUEUE_CONNECTION` | `sync` (los jobs se ejecutan al momento) |
| `WORKFLOW_STORE` | `memory` |
| `CACHE_STORE` | `memory` |
| `BROADCAST_CONNECTION` | `discard` |
| `MAIL_MAILER` | `log` |
| `SESSION_DRIVER` | `memory` |
| `OTEL_SDK_DISABLED` | `true` |

- Usa `laraveltest.RefreshDatabase`: migra la base de test y envuelve cada test en una transacción que se revierte.

## Helpers compartidos (`tests/tests.go`)

| Helper | Qué hace |
|---|---|
| `tests.Team(client, user, role)` | Crea un equipo con el usuario como miembro del rol dado. |
| `tests.Join(client, team, user, role)` | Añade un usuario a un equipo existente. |
| `tests.Incident(client, team, reporter)` | Crea un incidente del equipo. |
| `tests.APIToken(t, client, user, raw)` | Inserta un token de API con su hash y devuelve el modelo. |

## Aserciones más usadas

- HTTP: `AssertOK`, `AssertStatus`, `AssertRedirect`, `AssertRedirectContains`, `AssertRedirectToRoute`, `AssertRedirectBack`, `AssertRedirectBackWithErrors("campo")`.
- Inertia: `AssertInertia("Componente")`, `AssertProp("ruta.anidada", valor)`.
- Base de datos: `AssertDatabaseHas/Missing/Count`, `AssertModelExists`.
- Sesión: `AssertAuthenticatedAs`, `AssertGuest`.

## Fakes de subsistemas

| Subsistema | Fake | Ejemplo |
|---|---|---|
| Colas | `queuetest.New(client)` | `queued.AssertPushed(func(j queuetest.Job[jobs.NotifyOnCall]) bool {…})` |
| Mail | `mailtest.New(client)` | `emails.AssertQueued(func(m mails.IncidentOpened, _ mail.QueuedEmail) bool {…})` |
| Broadcasts | `broadcasttest.New(client)` | Comprobar que no hay canales públicos |
| HTTP saliente | `httpclienttest.New(client)` | `httpFake.AssertSent(func(req *httpclienttest.Request) bool {…})` |
| Slack | `slacktest.New(client)` | `slackFake.AssertSent(func(post slack.Post) bool {…})` |
| Storage | `laraveltest.FakeDisk("public")` | Subida de avatar con `client.Upload(...)` |
| Social login | `client.FakeSocial(provider, &social.Profile{…})` | Devuelve un cliente nuevo: `client = client.FakeSocial(...)` |

Trucos: `client.Travel(31 * time.Hour)` para probar el barrido de notificaciones, `client.SignedRoute(...)` para enlaces firmados, `client.Attempt(job)` para ejecutar un job suelto, `client.Route("nombre", "param", id)` para construir URLs.

## Organización de la suite

| Archivo | Cubre |
|---|---|
| `auth_test.go` | Landing, login/logout, registro, rate limits, onboarding, usernames |
| `incidents_test.go` | CRUD, validación, autorización cruzada, estados, asignación, API, escalado |
| `chat_test.go` | Chat general, privacidad, menciones, reacciones, avisos, borrado, broadcast |
| `teams_test.go` | Creación, slugs únicos, cambio de equipo, roles, borrado |
| `invitations_test.go` | Invitar, aceptar, email incorrecto, expiración, cancelar, duplicados |
| `settings_test.go` | Perfil, avatar, menciones, contraseña, sesiones, borrar cuenta |
| `passwords_test.go` | Reset completo (token extraído del email) y token inválido |
| `verification_test.go` | Aviso y enlace firmado de verificación |
| `tokens_test.go` | Crear/revocar tokens y aislamiento entre usuarios |
| `notifications_test.go` | Marcar leídas y aislamiento |
| `ops_test.go` | Búsqueda, paginación, webhook, SLA, limpieza, mail al owner |
| `integrations_test.go` | Slack (configurado/ausente) y social login (alta y vinculación) |
| `api_test.go` | API pública del scaffold |

## Ejecutar

```bash
go test ./...                                       # todo
go test ./tests/feature -run TestUsersCanReportAnIncident -v   # uno concreto
go test ./tests/feature                             # solo feature tests
```
