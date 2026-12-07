import { Link } from '@inertiajs/react';
import {
    Activity,
    ArrowRight,
    Bell,
    BookOpen,
    Cloud,
    Database,
    ExternalLink,
    Code2,
    KeyRound,
    Layers,
    Lock,
    type LucideIcon,
    Mail,
    MessageSquare,
    MessagesSquare,
    Search,
    Send,
    Server,
    ShieldCheck,
    Siren,
    Smartphone,
    Terminal,
    Users,
    Workflow,
    Zap,
} from 'lucide-react';

import ThemeToggle from '../components/ThemeToggle';

const features: Array<{ icon: LucideIcon; title: string; body: string }> = [
    {
        icon: Users,
        title: 'Teams & roles',
        body: 'Multi-tenant teams with owner, admin and member roles, team switching and strict isolation between tenants.',
    },
    {
        icon: Mail,
        title: 'Invitations',
        body: 'Invite by email with expiring tokens, accept or decline, cancel pending invites and reject duplicates.',
    },
    {
        icon: Siren,
        title: 'Incident lifecycle',
        body: 'Acknowledge, investigate, resolve, close or reopen. Every transition is validated and recorded.',
    },
    {
        icon: Activity,
        title: 'Activity timeline',
        body: 'A full audit trail of who changed what, plus threaded comments on every incident.',
    },
    {
        icon: MessagesSquare,
        title: 'Real-time chat',
        body: 'Team-wide channel and private 1:1 chats, replies, reactions, mentions and announcements.',
    },
    {
        icon: Bell,
        title: 'Notifications',
        body: 'In-app inbox delivered live over WebSockets on assignment, comment, mention and announcement.',
    },
    {
        icon: Search,
        title: 'Full-text search',
        body: 'Search incidents by relevance with filters for status, severity and team, all paginated.',
    },
    {
        icon: KeyRound,
        title: 'API tokens',
        body: 'Create and revoke hashed bearer tokens, then query the JSON API with throttling.',
    },
    {
        icon: ShieldCheck,
        title: 'Account security',
        body: 'Email verification, password reset, password change, session revocation and account deletion.',
    },
    {
        icon: Smartphone,
        title: 'Polished profile',
        body: 'Avatar uploads, unique usernames for mentions and a guided onboarding after sign-up.',
    },
    {
        icon: Workflow,
        title: 'Queues & workflows',
        body: 'Durable escalation workflows, queued mail and scheduled SLA sweeps on overdue incidents.',
    },
    {
        icon: Zap,
        title: 'Live by default',
        body: 'Reverb in Go pushes chat and incident updates to open pages with Inertia live props.',
    },
];

const steps = [
    {
        title: 'Create your account',
        body: 'Register with email or a social provider, pick a username and an avatar, then follow the onboarding.',
    },
    {
        title: 'Build your team',
        body: 'Create a team, invite teammates and choose their role. Teams never see each other’s data.',
    },
    {
        title: 'Handle incidents',
        body: 'Report, triage, assign, discuss and resolve. The timeline keeps every decision on record.',
    },
];

const stack: Array<{ icon: LucideIcon; name: string; detail: string }> = [
    {
        icon: Layers,
        name: 'Laravel for Go',
        detail: 'Routing, auth, policies, validation, models, queues, workflows, mail, broadcasts, search, cache and scheduling on plain net/http.',
    },
    {
        icon: Server,
        name: 'Go 1.27',
        detail: 'Compiled to a single binary, with goroutines serving requests, workers and WebSockets at once.',
    },
    {
        icon: Database,
        name: 'PostgreSQL',
        detail: 'Models, migrations, full-text search indexes, sessions, cache and queued jobs.',
    },
    {
        icon: MessageSquare,
        name: 'Inertia + React + TypeScript',
        detail: 'Server-driven pages with a typed React frontend, Tailwind CSS and Vite Plus.',
    },
    {
        icon: Cloud,
        name: 'Cloudflare Tunnel',
        detail: 'The app is exposed at a public hostname with TLS, DDoS protection and WebSockets, without opening ports.',
    },
    {
        icon: Lock,
        name: 'Security',
        detail: 'CSRF protection, rate limiting, hashed tokens, signed links, private broadcast channels and tenant checks.',
    },
];

const docs: Array<{ title: string; description: string; href: string }> = [
    {
        title: 'Laravel for Go documentation',
        description: 'The official framework guides for every subsystem used here.',
        href: 'https://laravel.com/go/docs',
    },
    {
        title: 'Cloudflare Tunnel',
        description: 'How the public ingress works, with zero inbound ports.',
        href: 'https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/',
    },
    {
        title: 'Inertia.js',
        description: 'The protocol that links Go handlers with the React pages.',
        href: 'https://inertiajs.com',
    },
    {
        title: 'PostgreSQL full-text search',
        description: 'The indexing behind incident search.',
        href: 'https://www.postgresql.org/docs/current/textsearch.html',
    },
];

export default function Landing() {
    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-200">
            <header className="sticky top-0 z-20 border-b border-zinc-800/60 bg-zinc-950/80 backdrop-blur">
                <div className="mx-auto flex max-w-6xl items-center justify-between gap-4 px-6 py-3">
                    <Link href="/" className="flex items-center gap-2 font-semibold tracking-tight text-white">
                        <span className="flex size-6 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                            <Siren className="size-3.5" />
                        </span>
                        Pulse
                    </Link>
                    <nav className="hidden items-center gap-5 text-sm text-zinc-400 md:flex" aria-label="Sections">
                        <a href="#features" className="transition hover:text-zinc-100">
                            Product
                        </a>
                        <a href="#context" className="transition hover:text-zinc-100">
                            Stack
                        </a>
                        <a href="#usage" className="transition hover:text-zinc-100">
                            Usage
                        </a>
                        <a href="#api" className="transition hover:text-zinc-100">
                            API
                        </a>
                        <a href="#docs" className="transition hover:text-zinc-100">
                            Docs
                        </a>
                    </nav>
                    <div className="flex items-center gap-3 text-sm">
                        <ThemeToggle />
                        <Link href="/login" className="hidden text-zinc-400 transition hover:text-zinc-100 sm:block">
                            Log in
                        </Link>
                        <Link
                            href="/register"
                            className="rounded-lg bg-red-500 px-3 py-1.5 font-medium text-white transition hover:bg-red-400"
                        >
                            Get started
                        </Link>
                    </div>
                </div>
            </header>

            <main>
                <section className="mx-auto max-w-6xl px-6 pb-16 pt-16 sm:pt-24">
                    <div className="max-w-3xl">
                        <span className="inline-flex items-center gap-2 rounded-full border border-zinc-800 px-3 py-1 text-xs text-zinc-400">
                            <ShieldCheck className="size-3.5 text-emerald-400" />
                            Incident management, built with Laravel for Go
                        </span>
                        <h1 className="mt-6 text-4xl font-semibold tracking-tight text-white sm:text-6xl">
                            Ship calmly.
                            <br />
                            Handle incidents like a pro.
                        </h1>
                        <p className="mt-6 max-w-xl text-lg leading-relaxed text-zinc-400">
                            Pulse is a full-stack incident cockpit: teams, tickets, real-time chat, live notifications
                            and a complete audit trail, compiled to a single Go binary.
                        </p>
                        <div className="mt-8 flex flex-wrap items-center gap-3">
                            <Link
                                href="/register"
                                className="inline-flex items-center gap-2 rounded-lg bg-red-500 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-red-400"
                            >
                                Create your team
                                <ArrowRight className="size-4" />
                            </Link>
                            <Link
                                href="/login"
                                className="rounded-lg border border-zinc-800 px-5 py-2.5 text-sm text-zinc-300 transition hover:bg-zinc-900"
                            >
                                I already have an account
                            </Link>
                        </div>
                        <p className="mt-4 text-xs text-zinc-500">Demo: test@example.com · password</p>
                    </div>
                </section>

                <section id="features" className="scroll-mt-20 border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading
                            eyebrow="Product"
                            title="Everything an on-call team needs"
                            description="One tool for the whole incident loop, from the first report to the post-mortem."
                        />
                        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {features.map((feature) => (
                                <div
                                    key={feature.title}
                                    className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5 transition hover:border-zinc-700"
                                >
                                    <feature.icon className="size-5 text-red-400" />
                                    <h3 className="mt-3 font-medium text-zinc-100">{feature.title}</h3>
                                    <p className="mt-1.5 text-sm leading-relaxed text-zinc-400">{feature.body}</p>
                                </div>
                            ))}
                        </div>
                    </div>
                </section>

                <section className="border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading eyebrow="How it works" title="From zero to on-call in three steps" />
                        <ol className="mt-8 grid gap-4 md:grid-cols-3">
                            {steps.map((step, index) => (
                                <li key={step.title} className="rounded-xl border border-zinc-800 p-5">
                                    <span className="flex size-7 items-center justify-center rounded-full bg-red-500/15 text-sm font-semibold text-red-400 ring-1 ring-red-500/30">
                                        {index + 1}
                                    </span>
                                    <h3 className="mt-3 font-medium text-zinc-100">{step.title}</h3>
                                    <p className="mt-1.5 text-sm leading-relaxed text-zinc-400">{step.body}</p>
                                </li>
                            ))}
                        </ol>
                    </div>
                </section>

                <section id="context" className="scroll-mt-20 border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading
                            eyebrow="Context"
                            title="What it is built with, and why"
                            description="Pulse is a showcase of a full Laravel application written in idiomatic Go: compiled performance with Laravel ergonomics, exposed through Cloudflare."
                        />
                        <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                            {stack.map((item) => (
                                <div key={item.name} className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                                    <div className="flex items-center gap-2 text-zinc-100">
                                        <item.icon className="size-4 text-red-400" />
                                        <h3 className="font-medium">{item.name}</h3>
                                    </div>
                                    <p className="mt-2 text-sm leading-relaxed text-zinc-400">{item.detail}</p>
                                </div>
                            ))}
                        </div>
                    </div>
                </section>

                <section id="usage" className="scroll-mt-20 border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading
                            eyebrow="Usage"
                            title="Run it locally or try the demo"
                            description="Go 1.27, Node.js and PostgreSQL are the only requirements."
                        />
                        <div className="mt-8 grid gap-4 lg:grid-cols-2">
                            <div className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                                <div className="flex items-center gap-2 text-sm text-zinc-300">
                                    <Terminal className="size-4 text-red-400" />
                                    Quick start
                                </div>
                                <pre className="mt-3 overflow-x-auto rounded-lg bg-zinc-950 p-4 text-xs leading-relaxed text-zinc-300 ring-1 ring-zinc-800">
                                    {`laravel migrate --seed --force   # database + demo data
laravel dev                     # server + queue worker + Vite
laravel reverb:start            # WebSockets, in another terminal

go test ./...                   # behavior test suite`}
                                </pre>
                            </div>
                            <div className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                                <div className="flex items-center gap-2 text-sm text-zinc-300">
                                    <Users className="size-4 text-red-400" />
                                    Demo accounts
                                </div>
                                <table className="mt-3 w-full text-left text-sm">
                                    <thead className="text-xs uppercase tracking-wide text-zinc-600">
                                        <tr>
                                            <th className="pb-2 font-medium">Email</th>
                                            <th className="pb-2 font-medium">Role in Acme</th>
                                        </tr>
                                    </thead>
                                    <tbody className="text-zinc-300">
                                        <tr className="border-t border-zinc-800">
                                            <td className="py-2">test@example.com</td>
                                            <td className="py-2 text-zinc-500">owner</td>
                                        </tr>
                                        <tr className="border-t border-zinc-800">
                                            <td className="py-2">ana@example.com</td>
                                            <td className="py-2 text-zinc-500">admin</td>
                                        </tr>
                                        <tr className="border-t border-zinc-800">
                                            <td className="py-2">luis@example.com</td>
                                            <td className="py-2 text-zinc-500">member</td>
                                        </tr>
                                    </tbody>
                                </table>
                                <p className="mt-3 text-xs text-zinc-500">
                                    All seeded accounts use the password “password”.
                                </p>
                            </div>
                        </div>
                    </div>
                </section>

                <section id="api" className="scroll-mt-20 border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading
                            eyebrow="API"
                            title="Programmatic access"
                            description="Create a bearer token under Settings → API tokens and query your teams’ incidents as JSON."
                        />
                        <pre className="mt-8 overflow-x-auto rounded-xl border border-zinc-800 bg-zinc-900/40 p-5 text-xs leading-relaxed text-zinc-300">
                            {`curl -H "Authorization: Bearer <token>" \\
  "https://pulse-ui.sazardev.stream/api/incidents?severity=critical&page=1"

# 200 {
#   "current_page": 1, "data": [ { "id": 4, "title": "...", ... } ],
#   "per_page": 15, "total": 1, "next_page_url": null
# }
# 401 without a token · 60 requests/minute per token`}
                        </pre>
                    </div>
                </section>

                <section id="docs" className="scroll-mt-20 border-t border-zinc-800/60">
                    <div className="mx-auto max-w-6xl px-6 py-16">
                        <SectionHeading eyebrow="Documentation" title="Go deeper" />
                        <div className="mt-8 grid gap-4 sm:grid-cols-2">
                            {docs.map((doc) => (
                                <a
                                    key={doc.title}
                                    href={doc.href}
                                    target="_blank"
                                    rel="noreferrer"
                                    className="group flex items-start gap-3 rounded-xl border border-zinc-800 bg-zinc-900/40 p-5 transition hover:border-zinc-700"
                                >
                                    <BookOpen className="mt-0.5 size-4 shrink-0 text-red-400" />
                                    <span className="min-w-0">
                                        <span className="flex items-center gap-1.5 font-medium text-zinc-100">
                                            {doc.title}
                                            <ExternalLink className="size-3 text-zinc-600 transition group-hover:text-zinc-400" />
                                        </span>
                                        <span className="mt-1 block text-sm text-zinc-400">{doc.description}</span>
                                    </span>
                                </a>
                            ))}
                        </div>
                    </div>
                </section>
            </main>

            <footer className="border-t border-zinc-800/60">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-8 text-xs text-zinc-600">
                    <span>Pulse · Laravel for Go · Cloudflare · {new Date().getFullYear()}</span>
                    <div className="flex items-center gap-4">
                        <a
                            href="https://laravel.com/go/docs"
                            target="_blank"
                            rel="noreferrer"
                            className="transition hover:text-zinc-400"
                        >
                            Laravel Go docs
                        </a>
                        <a
                            href="https://github.com/sazardev/pulse"
                            target="_blank"
                            rel="noreferrer"
                            className="flex items-center gap-1 transition hover:text-zinc-400"
                        >
                            <Code2 className="size-3.5" />
                            GitHub
                        </a>
                    </div>
                </div>
            </footer>
        </div>
    );
}

function SectionHeading({ eyebrow, title, description }: { eyebrow: string; title: string; description?: string }) {
    return (
        <div className="max-w-2xl">
            <div className="text-xs font-semibold uppercase tracking-wider text-red-400/80">{eyebrow}</div>
            <h2 className="mt-2 text-2xl font-semibold tracking-tight text-white sm:text-3xl">{title}</h2>
            {description && <p className="mt-2 text-sm leading-relaxed text-zinc-400">{description}</p>}
        </div>
    );
}
