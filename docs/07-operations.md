# 07 · Operación

## Variables de entorno (`.env`)

| Grupo | Variables |
|---|---|
| App | `APP_NAME`, `APP_ENV`, `APP_KEY`, `APP_DEBUG`, `APP_URL` |
| Base de datos | `DATABASE_URL` (Postgres), `DB_READ_HOSTS`, `DB_STICKY` |
| Sesión | `SESSION_DRIVER` (database), `SESSION_LIFETIME`, `SESSION_ENCRYPT` |
| Cache / colas | `CACHE_STORE` (database o redis), `QUEUE_CONNECTION` (database o redis), `DB_QUEUE_*`, `REDIS_URL` |
| Broadcast | `BROADCAST_CONNECTION=reverb`, `REVERB_APP_ID/KEY/SECRET`, `REVERB_HOST/PORT/SCHEME`, `VITE_REVERB_*` |
| Mail | `MAIL_MAILER` (`log` en desarrollo), `MAIL_FROM_*`, `RESEND_API_KEY` |
| SMS | `SMS_SENDER=log`, `SMS_FROM`, `TELNYX_*` |
| Slack | `SLACK_BOT_TOKEN`, `SLACK_SIGNING_SECRET`, `SLACK_WEBHOOK_URL` |
| On-call / alertas | `ON_CALL_PHONE`, `ALERT_WEBHOOK_URL`, `SLACK_WEBHOOK_URL` |
| Social login | `GOOGLE_CLIENT_ID/SECRET`, `GITHUB_CLIENT_ID/SECRET`, `MICROSOFT_CLIENT_ID/SECRET` |
| Storage | `FILESYSTEM_DISK` |

Slack, webhooks, SMS y social login son **opcionales**: sin sus variables simplemente no se envían (o el proveedor responde 404 en social login).

## Comandos

```bash
laravel dev                    # servidor + queue worker + Vite (desarrollo)
laravel serve --port 8000       # solo el servidor
laravel migrate                # aplica migraciones pendientes
laravel migrate:fresh --seed   # reconstruye la base y siembra datos demo
laravel db:seed                # solo el seeder
laravel route:list             # rutas y handlers
laravel list                   # todos los comandos
laravel token:issue EMAIL      # crea un token de API e imprime el valor
laravel reverb:start           # servidor WebSocket
laravel queue:work             # worker de colas
laravel queue:failed           # jobs fallidos
laravel workflow:list          # runs de workflow
laravel workflow:show ID
laravel workflow:recover       # despertar runs atrasados
laravel down                   # modo mantenimiento (responde 503 a todo salvo /up)
laravel up                     # salir de mantenimiento
```

Los mismos comandos están disponibles como `make down` / `make up`.

El scheduler se ejecuta con `schedule:run` (cron cada minuto o el worker de `laravel dev`).

## Tareas programadas (`commands/schedule.go`)

| Tarea | Frecuencia | Qué hace |
|---|---|---|
| `check-slas` | cada 5 min | Escala incidentes con SLA vencido y sin escalar aún (`escalated_at`), despachando `EscalateIncident`. |
| `prune-notifications` | diario | Borra notificaciones leídas con más de 30 días. |

## Despliegue actual

La app corre en esta máquina y se expone con **Cloudflare Tunnel** (sin abrir puertos):

```
https://pulse-ui.sazardev.stream      → http://127.0.0.1:8000   (app)
wss://pulse-socket.sazardev.stream    → http://127.0.0.1:8080   (Reverb)
```

| Pieza | Ubicación |
|---|---|
| Servicio app | `pulse-app.service` (servicio de usuario): ejecuta `deploy/cloudflare/run.sh` → build Vite + `go build` + servidor + queue worker + Reverb |
| Servicio túnel | `pulse-tunnel.service` (servicio de usuario): `cloudflared tunnel run pulse` |
| Config del túnel | `~/.cloudflared/pulse.yml` (túnel `pulse`, remoto/local según instalación) |
| Referencia en el repo | `deploy/cloudflare/{config.yml,.env.production.example,run.sh}` |

Gestión:

```bash
systemctl --user status pulse-app pulse-tunnel
systemctl --user restart pulse-app       # tras cambios de código
journalctl --user -u pulse-app -f        # logs
```

Nota: los servicios de usuario arrancan al iniciar sesión. Para que corran sin sesión abierta haría falta *lingering* (`loginctl enable-linger sazar`, requiere sudo).

Cloudflare no puede ejecutar este backend en Workers: el plan gratis se usa para el túnel (TLS, DDoS, WebSockets) y la app vive en la máquina.

## Automatización (CI/CD)

| Workflow | Disparador | Qué hace |
|---|---|---|
| `tests.yml` | push / PR | Postgres 17 de servicio, `go vet`, formato, `go test -race`, cobertura (~71% del código con `-coverpkg`), fuzz smoke (10s por objetivo), benchmarks smoke, build y typecheck del frontend |
| `lint.yml` | push / PR | `golangci-lint` (incluye `gosec`), `govulncheck` y escaneo de secretos con `gitleaks` |
| `deploy.yml` | tag `v*` o manual | Despliega en esta máquina vía runner self-hosted |
| `release.yml` | tag `v*` | Crea la GitHub Release con notas generadas |

**Runner self-hosted**: `pulse-local` (servicio de usuario `actions-runner.service`, `~/actions-runner`), etiquetas `self-hosted`, `pulse`. El workflow de deploy ejecuta `deploy/cloudflare/deploy.sh [ref]`, que hace fetch del ref, build, migraciones, reinicio del servicio y health-check; si la app no responde, **revierte** al ref anterior y lo reconstruye.

Despliegue manual equivalente:

```bash
./deploy/cloudflare/deploy.sh main
# o forzar un tag:
./deploy/cloudflare/deploy.sh v0.6.0
```

**Dependencias y seguridad**: `dependabot.yml` abre PRs semanales para Go, npm y GitHub Actions; los escaneos de vulnerabilidades y secretos corren en cada push.

**Fuzzing y benchmarks** en local:

```bash
go test -fuzz=FuzzExtractMentions -fuzztime=30s ./actions
go test -fuzz=FuzzSafeName -fuzztime=30s ./handlers/attachments
go test -bench=. -run='^$' ./actions ./tests/feature
```

**Protección de rama**: GitHub exige GitHub Pro para proteger ramas en repositorios privados; si el repo se hace público (o se sube a Pro), se pueden marcar los checks de tests/lint como obligatorios.

## Primer arranque desde cero

```bash
laravel migrate --seed --force
laravel dev
laravel reverb:start   # otra terminal
```

## Troubleshooting

| Síntoma | Causa / solución |
|---|---|
| Página 500 con "isn't in the manifest" | El servidor compiló el frontend antes que el cambio. `npm run build` y reiniciar. |
| Redirige siempre a `/onboarding` | Usuario sin equipo: crea uno o acepta una invitación. |
| Redirect a `/teams/create` | Usuario onboarded pero sin equipo. |
| 500 en `/incidents/create` por tabla `features` | Falta migrar: `laravel migrate`. |
| Emails no llegan | `MAIL_MAILER=log` en desarrollo: el contenido va al log (`journalctl --user -u pulse-app`). |
| No sé el enlace de verificación/reset | Está en el log del mailer `log`. |
| WebSockets no actualizan | Reverb debe estar corriendo (lo arranca `pulse-app`) y `BROADCAST_CONNECTION=reverb`. |
| 403 al suscribirse a un canal privado | No eres miembro del recurso o el túnel no firma (revisa `REVERB_APP_SECRET`). |
| Login bloqueado | Rate limit: 5 intentos/minuto por email+IP. |
| API 401 | Token ausente/revocado; genera con `laravel token:issue` o desde Ajustes → API tokens. |

## Seguridad operativa

- `.env` está en `.gitignore`: nunca se commitean secretos.
- Los tokens de API se guardan hasheados (SHA-256) y se muestran una sola vez.
- Los canales de broadcast privados se autorizan en `routes/channels.go`.
- El aislamiento entre equipos responde 404 para no filtrar la existencia de recursos.
