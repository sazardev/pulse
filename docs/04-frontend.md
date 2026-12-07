# 04 · Frontend

React 19 + TypeScript + Tailwind 4 servido por Inertia 3. El código está en `resources/js/`.

## Punto de entrada

`resources/js/app.tsx`:

```tsx
configureEcho({ broadcaster: 'reverb', namespace: false });

void createInertiaApp({
    serverHead: true,
    progress: { color: '#F53003' },
    live: echo(),
});
```

- `configureEcho`: Laravel Echo contra Reverb (WebSockets).
- `live: echo()`: habilita las **Inertia live props** (el servidor marca una prop como "en vivo" y el cliente se suscribe sola).
- Cada página es un componente en `resources/js/pages/` cuyo nombre coincide con `inertia.Render("Chat/Show", ...)` → `pages/Chat/Show.tsx`.

La plantilla raíz es `resources/views/app.html`: monta el JSON de la página, Vite y el head del servidor, más un script anti-flash que aplica el tema guardado antes de pintar.

## Layouts

| Layout | Uso |
|---|---|
| `layouts/AppLayout.tsx` | Páginas autenticadas: sidebar con buscador de equipo actual, navegación con iconos y estado activo, campana de notificaciones en vivo, usuario y logout. En móvil se convierte en barra superior. |
| `layouts/AuthLayout.tsx` | Login, registro, reset, verificación e invitación: tarjeta centrada con logo y toggle de tema. |

## Componentes

| Archivo | Contenido |
|---|---|
| `components/ui.tsx` | `SeverityBadge`, `StatusBadge`, `RoleBadge`, `Avatar` (foto o iniciales), `formatDate`, `formatDay` |
| `components/form.tsx` | Tokens `inputClass` / `buttonClass` y `Field`, `Input`, `Textarea`, `Select`, `Button` |
| `components/page.tsx` | `BackLink`, `PageHeader`, `EmptyState`, `SectionTitle` |
| `components/social.tsx` | Botones de login social (solo si el backend expone proveedores) |
| `components/ThemeToggle.tsx` | Alterna `data-theme` en `<html>` y lo guarda en `localStorage` |

## Tema claro/oscuro

- El HTML arranca con `data-theme` fijado por un script inline (`app.html`) según `localStorage` o `prefers-color-scheme`: sin parpadeo.
- `ThemeToggle` conmuta y persiste.
- La UI está escrita en oscuro; `resources/css/app.css` define una **capa de remapeo** para `[data-theme='light']` que invierte superficies (zinc-950/900/800), textos y bordes. Los acentos (rojo, ámbar, esmeralda) conservan su tinte con texto más oscuro para mantener contraste.

## Tipos

`types/index.ts` describe todo lo que viaja por props: `User`, `Team`, `TeamMember`, `Invitation`, `Comment`, `Activity`, `UserNotification`, `APIToken`, `Incident`, `Paginated<T>`, `Conversation`, `Message`, `MessageReaction` y `SharedProps` (props globales de Inertia).

## Mapa de páginas

```
pages/
├── Landing.tsx                 /            (pública)
├── Auth/{Login,Register,ForgotPassword,ResetPassword,VerifyEmail}.tsx
├── Onboarding/Show.tsx         /onboarding
├── Teams/{Index,Create,Show}.tsx
├── Invitations/Show.tsx        /invitations/{token}
├── Incidents/{Index,Create,Show,Edit}.tsx
├── Chat/Show.tsx               /chat/{conversation}
├── Notifications/Index.tsx
├── Settings/{Profile,Security,Tokens}.tsx
└── Error.tsx                   Página de errores Inertia
```

## Patrones

**Formularios**: `<Form action="…" method="post|put|delete">` de Inertia (maneja CSRF, errores de validación, `processing` y reset). En el chat se usa `useForm` porque el composer necesita control total (Enter para enviar, autocompletado de menciones, auto-grow).

**Props en vivo** (reactividad sin recargar):

| Página | Prop en vivo | Evento |
|---|---|---|
| `Incidents/Show` | `incident`, `comments` | `IncidentUpdated` en canal privado del incidente |
| `Chat/Show` | `messages` | `ChatUpdated` en canal privado de la conversación |
| Layout (campana) | contador local | `NotificationCreated` escuchado con `useEcho` en `users.{id}` |

**Chat**: burbujas alineadas (propias a la derecha), agrupación por autor y día, separadores de fecha, autocompletado de `@` navegable con teclado, reacciones con iconos lucide, hilo de respuesta, modo anuncio, y composer con `Enter`/`Shift+Enter`.

**Accesibilidad**: roles `log`/`listbox`/`option`, `aria-live` en mensajes, `aria-label`/`aria-pressed`/`aria-current` en controles, foco visible y navegación por teclado.

**Iconos**: todo el cromo de UI usa `lucide-react`; no hay emojis decorativos (las reacciones son claves de dominio representadas con iconos).

## Comandos

```bash
npm run types:check   # tsc --noEmit
npm run check         # lint/format (Vite Plus)
npm run check:fix
npm run build         # compila a public/build (manifest que lee el servidor)
```
