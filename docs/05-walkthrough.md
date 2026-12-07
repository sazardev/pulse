# 05 · Recorrido paso a paso del código

Este documento sigue dos flujos completos para que veas cómo encajan todas las piezas. Abre los archivos en el orden indicado.

## Flujo A · Un request normal: `GET /app`

1. **`main.go`** llama a `laravel.Run(bootstrap.Options())`.
2. **`bootstrap/app.go`** compone la app: rutas, middleware, drivers, servicios…
3. El framework entra en el **ciclo del request** (ver `01-architecture.md`):
   - middleware globales → grupo `web` (sesión, `auth.Session`, Inertia).
   - `auth.Authenticate` exige sesión (si no hay, `302 /login`).
   - `teams.Resolve` (`support/teams/teams.go`) lee `team_id` de la sesión, valida membresía y mete el equipo en el contexto. Sin equipo: `/onboarding` o `/teams/create`.
4. **`routes/web.go`** enruta al handler: `route.Get("/app", incidents.Index).Name("dashboard")`.
5. **`handlers/incidents/incidents.go` → `Index`**:
   - `teamctx.FromContext(r)` recupera el equipo.
   - `r.Query[Filters]()` valida los filtros de la query string.
   - Si hay `search`: `search.Query[models.Incident](term).WhereEq("team_id", …)`; si no: `filter(team.ID, filters)` con `model.Query`. Ambos terminan en `.Paginate(r, r.Page(9))`.
   - Las estadísticas por estado se cachean 30 s (`cache.Remember`) y las 5 queries corren en paralelo (`task.Run`).
   - `head.Merge(...)` ajusta el título de la página.
   - Devuelve `inertia.Render("Incidents/Index", inertia.Props{...})`.
6. Inertia responde con `app.html` + el JSON `{component, props, url}`.
7. En el navegador, `resources/js/app.tsx` resuelve `pages/Incidents/Index.tsx`, que recibe las props tipadas de `types/index.ts` y pinta la lista con `AppLayout`.

## Flujo B · Escribir en `POST /incidents` (crear incidente)

1. Ruta (`routes/web.go`) → `incidents.Store`, dentro del grupo con `teams.Resolve`.
2. `team := teamctx.FromContext(r)` y `user := models.CurrentUser(r)`.
3. `r.Validate[StoreIncident]()`:
   - El struct (`title`, `description`, `category`, `severity`) declara `Rules()` con `validation.For` → `rule.Field(...)`.
   - Si falla, `web.Fail(err)` redirige de vuelta con los errores en el campo correcto (o 422 a la API).
4. Se construye el modelo `models.Incident` con `team_id`, `user_id`, `sla_due_at` (según severidad) y `status: open`, y se guarda con `model.Create(r, &incident)`.
5. `actions.RecordActivity(...)` inserta una entrada en `activities`.
6. `event.Dispatch(r, events.IncidentOpened{...})` dispara los listeners registrados en `listeners.All`:
   - `NotifyOnCall` → encola `jobs.NotifyOnCall` → notificación mail al owner + SMS al on-call si hay número.
   - `NotifyWebhook` → encola `jobs.NotifyWebhook` → POST JSON con el HTTP client.
   - `NotifySlack` → encola `jobs.NotifySlack` → mensaje Block Kit si hay webhook.
   - `StartEscalation` → `workflow.Start(ctx, workflows.Escalation{...})`.
7. El queue worker ejecuta los jobs (en tests, la cola `sync` los ejecuta al momento o se faked con `queuetest`).
8. `inertia.Flash(...)` + `web.RedirectRoute("incidents.show", ...)`.

## Flujo C · Un mensaje de chat en tiempo real

1. `POST /chat/{conversation}/messages` → `messages.Store`.
2. `model.FromRoute[models.Conversation](r, "conversation")` carga la conversación por el `{conversation}` de la URL (404 si no existe).
3. `auth.Authorize(r, models.PostInConversation(&conversation))` comprueba acceso (general = miembro del equipo; privado = miembro de la conversación).
4. Validación, creación del `Message` y menciones:
   - `actions.ExtractMentions(body)` encuentra `@handle`.
   - `actions.NotifyMentions(...)` crea `user_notifications` para los miembros mencionados y emite `NotificationCreated`.
5. `event.Dispatch(r, events.ChatUpdated{ConversationID})`:
   - `ChatUpdated.BroadcastOn()` devuelve el canal **privado** `conversations.{id}`.
   - El framework encola la publicación en Reverb.
6. El navegador suscrito al canal recibe el evento. El `messages` de la página es una **live prop** (`inertia.Live(messages, events.ChatUpdated{...})`), así que Inertia hace una recarga parcial y el mensaje aparece sin recargar la página.
7. La campana de notificaciones (`AppLayout` → `useEcho('users.{id}', 'NotificationCreated')`) suma el contador y muestra un aviso al instante.

## Flujo D · Login

1. `GET /login` → `sessions.Create` → página `Auth/Login`.
2. El formulario `<Form action="/login" method="post">` envía email/contraseña.
3. `sessions.Store`: valida (`Login.Rules`), aplica rate limit (`rate.Check`, `rate.Hit` al fallar), llama a `auth.Attempt`, que verifica la contraseña bcrypt, regenera la sesión y guarda el usuario.
4. `auth.RedirectIntendedRoute("dashboard")` → `/app` (o la URL que el usuario intentaba antes).
5. En cada request siguiente, `auth.Session` carga el usuario desde la sesión y `models.CurrentUser(r)` lo devuelve.

## Cómo seguir el código tú mismo

```bash
# Ver todas las rutas y sus handlers
laravel route:list

# Ver los comandos de consola (incluye token:issue)
laravel list

# Correr un test concreto y leer qué hace
go test ./tests/feature -run TestUsersCanReportAnIncident -v
```

Sugerencia de orden de lectura: `bootstrap/app.go` → `routes/web.go` → `models/` → `handlers/incidents` → `handlers/conversations` y `handlers/messages` → `events/` + `listeners/` + `jobs/`.
