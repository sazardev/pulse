# 08 · Opiniones, estructura, arquitectura, mejores usos y escenarios

Un documento más reflexivo: qué decide Laravel por ti (y por qué), cómo está estructurado Pulse, qué prácticas conviene seguir y en qué casos tiene sentido este stack.

## 1 · "Lo opinado": qué decide Laravel por ti

Laravel for Go es un framework **opinado**: prefiere una forma clara de hacer las cosas frente a tres maneras configurables. En este proyecto se nota en:

| Opinión del framework | Cómo se ve en Pulse | Por qué |
|---|---|---|
| **Todo se registra explícitamente** | `bootstrap/app.go` lista rutas, migraciones, seeders, comandos, schedule, listeners, jobs, workflows, features y servicios | Nada de autodescubrimiento mágico: al leer un archivo sabes qué existe. Olvidar un registro es visible |
| **Modelos como structs planos** | `models/` sin tipo base, relaciones por tags | El modelo es Go normal: se serializa, se testea y se entiende sin conocer un ORM opaco |
| **Sin lazy loading** | Siempre `.With("user")`, `.With("reactions")` | Evita el clásico N+1 escondido; si falta una relación, el JSON la omite (`omitzero`) y el test lo delata |
| **Un guard de sesión por tipo de usuario** | `auth.Session[models.User]{}` | Roles se modelan en `User` y en políticas, no con guards paralelos |
| **Contexto primero** | `ctx context.Context` en acciones, jobs, queries | Cancelación, tracing, equipo actual y usuario viajan por el contexto sin parámetros globales |
| **Handlers finos y orientados a recursos** | `handlers/<recurso>` con `Index/Show/Store/Update/Destroy`; verbos raros → sub-recurso (`incidentstatuses`, `invitationacceptances`) | Cada paquete hace una cosa y se lee como un resumen HTTP |
| **Políticas junto al modelo** | `ViewTeam`, `UpdateIncident`, `ViewConversation` en `models/*.go` | La regla de negocio vive al lado del dato que protege |
| **Migraciones forward-only** | 21 migraciones sin `down` | En producción se corrige hacia delante; en local se rehace con `migrate:fresh` |

### Decisiones opinadas *nuestras* (y su coste)

Estas no las impone el framework; las tomamos en Pulse:

- **Multi-tenant por equipo con middleware**: el equipo actual se resuelve una vez por request y viaja en el contexto. Coste: todos los handlers deben usar `teamctx.FromContext`. Beneficio: ninguna query puede olvidarse del filtro de equipo si usa el contexto.
- **404 en vez de 403 entre equipos**: `auth.DenyAsNotFound()` no revela si un recurso ajeno existe. Coste: depurar permisos es menos obvio. Beneficio: no se filtra información.
- **Tokens de API hasheados y mostrados una sola vez**: si se pierde, se revoca. Coste: no se pueden volver a ver. Beneficio: una brecha de base de datos no da tokens utilizables.
- **Reacciones como claves de dominio** (`like`, `love`…) en lugar de emojis: la UI decide cómo representarlas (hoy iconos lucide). Coste: no se puede reaccionar con cualquier emoji. Beneficio: UI coherente y sin dependencias de renderizado de emojis.
- **Chat general por equipo, creado perezosamente**: no hay que sembrar conversaciones al crear equipos. Coste: la primera visita hace un `find-or-create`. Beneficio: cero datos iniciales y funciona con equipos antiguos.
- **Notificaciones propias en tabla** en lugar del canal de base de datos (que el framework no trae): campana, contador y bandeja bajo control.

## 2 · Estructura de archivos (y por qué)

```
main.go            → 3 líneas: arranca el framework
bootstrap/app.go   → el "grafo" de la aplicación: composición explícita
routes/            → contrato HTTP: qué URL hace qué
handlers/          → adaptadores HTTP (validan, autorizan, responden)
actions/           → lógica de dominio reutilizable, sin HTTP
models/            → datos + relaciones + políticas
events/ listeners/ → desacoplo de efectos secundarios
jobs/              → trabajo asíncrono con reintentos
workflows/         → procesos largos durables
mails/ notifications/ → formatos de comunicación saliente
services/          → dependencias externas/configuración de la app
support/           → utilidades transversales (contexto de equipo)
tasks/ commands/   → operaciones programadas y de consola
database/          → esquema, factories y seeders
resources/js/      → frontend Inertia (pages, layouts, components, types)
tests/             → suite de comportamiento + helpers
deploy/ docs/      → infraestructura y documentación
```

La regla: **las dependencias apuntan hacia dentro**. `handlers → actions → models`. Un modelo nunca importa un handler. Un evento no conoce quién lo escucha. Los paquetes se organizan por dominio, no por tipo técnico ("todo lo de chat junto"), y un archivo crece dentro de su dominio antes de abrir un paquete nuevo.

## 3 · Arquitectura

```
┌────────────────────────── HTTP ──────────────────────────┐
│ middleware global → web: sesión · auth.Session · Inertia │
│ → ruta → Authenticate → teams.Resolve → handler          │
└───────────────┬──────────────────────────────┬───────────┘
                │                              │
        acciones de dominio            respuesta
        actions/ (ctx)                  Inertia · redirect · JSON
                │
        models/ (datos + políticas)
                │
   eventos → listeners → jobs → queue worker
                     └→ workflows (durables)
                     └→ broadcast (Reverb) → navegador (live props)
                     └→ mail / SMS / Slack / webhook
```

Puntos de diseño:

- **Un solo binario**: el servidor HTTP, el worker de colas y Reverb son el mismo ejecutable (`laravel dev` los arranca juntos; en producción `run.sh`).
- **El request nunca espera cosas lentas**: mail, Slack, webhook y workflow se encolan.
- **Dos planos de estado**: PostgreSQL para lo durable; sesión para lo efímero del request (equipo actual, flash).
- **Reactividad por eventos**: los canales privados de Reverb empujan cambios a Inertia live props; no hay polling.

## 4 · Mejores usos (lo que ha funcionado aquí)

Haz:

1. **Valida en structs dedicados**, nunca directamente en el modelo (`r.Validate[StoreIncident]()`, no `r.Validate[models.Incident]()`).
2. **Autoriza explícitamente** cada recurso: autenticación no es autorización. Y para recursos de otro tenant, 404.
3. **Carga lo que vas a mostrar** (`.With(...)`) y usa `WithCount` si solo necesitas contar.
4. **Usa `date.Now(ctx)`** en vez de `time.Now()`: los tests pueden viajar en el tiempo.
5. **Mantén los handlers como resúmenes HTTP** y baja la lógica multi-paso a `actions/`.
6. **Encapsula efectos externos en jobs** con datos serializables (IDs, nunca conexiones ni `*web.Request`).
7. **Escribe el test antes de confiar**: happy path, validación, invitado, sin permiso, cross-tenant.
8. **Nombra rutas** que el framework busca (`login`, `dashboard`, `password.reset`, `verification.notice/verify`) para que los redirects automáticos funcionen.
9. **Trata el `.env` como secreto** y el `public/build` como artefacto (ambos en `.gitignore`).

Evita:

- Leer input sin tipar o mezclar query string con body.
- `time.Sleep` dentro de un workflow (usa `run.Sleep`).
- Devolver 403 cuando revelar la existencia ya es un problema.
- Anidar lógica de negocio en las plantillas o en las páginas React más allá de la presentación.
- Ejecutar en el request lo que puede ir a la cola.

## 5 · Casos y escenarios

### Dónde brilla

| Escenario | Por qué encaja |
|---|---|
| **SaaS multi-tenant de equipos** | Sesiones + roles + políticas + aislamiento por tenant es el pan de cada día de Laravel |
| **Herramientas internas de operaciones** | Colas, workflows durables, mail y scheduler ya vienen incluidos |
| **Dashboards en tiempo real** | Reverb + Inertia live props sin montar un segundo stack |
| **APIs + vistas en el mismo binario** | Rutas `web` y `api` separadas con guards distintos |
| **Despliegue discreto** | Un binario detrás de Cloudflare Tunnel: sin Docker, sin nginx, sin puertos abiertos |
| **Equipos que quieren tipado fuerte** | Go + structs validados en compilación y en runtime |

### Escenarios concretos de Pulse

- **Guardia on-call**: se reporta un incidente crítico → mail al owner, SMS al on-call, webhook y Slack, workflow de escalado si nadie acusa, SLA barrido cada 5 minutos.
- **Sala de guerra**: chat general con menciones, hilos y avisos; notificaciones en vivo para quien no está mirando.
- **Gestión de equipo**: invitar por email, aceptar enlace, roles owner/admin/member, cambio de equipo.
- **Automatización**: `token:issue` para CI, API JSON paginada con throttling, webhooks salientes.

### Dónde NO es la mejor opción

| Escenario | Alternativa más razonable |
|---|---|
| Web frontal con mucha interactividad cliente y backend mínimo | Next.js/SvelteKit directo |
| ML pesado o procesamiento numérico intensivo | Go para el servicio + Python para el modelo |
| Equipo que necesita el ecosistema PHP maduro (composer, paquetes Laravel PHP existentes) | Laravel PHP |
| Tareas de una sola vez o scripts | Go plano o el CLI del framework |
| Sitio estático o blog | Generador estático |

### Contexto de madurez

Laravel for Go está en **beta pre-1.0**: las APIs pueden cambiar. Para un proyecto de aprendizaje o un producto interno es perfecto; para algo crítico conviene fijar la versión (`go.laravel.com v0.2.0`) y revisar el changelog antes de actualizar (ver skill `upgrading-laravel-go` del proyecto).

## 6 · Escenario de decisión en 30 segundos

1. ¿Necesitas full-stack con vistas reactivas y base de datos relacional? → sí: Laravel for Go.
2. ¿El dominio es multi-usuario con permisos? → políticas + tenant check.
3. ¿Hay trabajo lento (mail, terceros, esperas)? → colas y workflows.
4. ¿Necesitas actualizaciones en vivo? → eventos + canales privados + live props.
5. ¿Lo vas a exponer a Internet? → TLS en el borde (Cloudflare), cookies seguras, throttling, tokens hasheados.
6. ¿Dudas del diseño? → escribe el test de comportamiento; si es incómodo de testear, el handler hace demasiado.
