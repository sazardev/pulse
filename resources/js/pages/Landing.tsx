import { Link } from '@inertiajs/react';

import ThemeToggle from '../components/ThemeToggle';

const features = [
    {
        title: 'Multi-team by design',
        body: 'Roles, invitations and strict isolation between teams. Incidents from another team simply do not exist for you.',
    },
    {
        title: 'A real incident lifecycle',
        body: 'Acknowledge, investigate, resolve, close or reopen. Every transition is validated and recorded.',
    },
    {
        title: 'Built for the whole team',
        body: 'Assignments, comments, mentions, in-app notifications and a timeline of who did what, when.',
    },
    {
        title: 'Compiled Go, Laravel ergonomics',
        body: 'Typed models, queues, durable workflows and WebSockets over plain net/http and goroutines.',
    },
];

export default function Landing() {
    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-200">
            <header className="mx-auto flex max-w-6xl items-center justify-between px-6 py-5">
                <div className="flex items-center gap-2 font-semibold tracking-tight text-white">
                    <span className="flex size-6 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">●</span>
                    Pulse
                </div>
                <nav className="flex items-center gap-4 text-sm">
                    <ThemeToggle />
                    <Link href="/login" className="text-zinc-400 transition hover:text-zinc-100">
                        Log in
                    </Link>
                    <Link href="/register" className="rounded-lg bg-red-500 px-3 py-1.5 font-medium text-white transition hover:bg-red-400">
                        Get started
                    </Link>
                </nav>
            </header>

            <main>
                <section className="mx-auto max-w-6xl px-6 pb-20 pt-16 sm:pt-24">
                    <div className="max-w-3xl">
                        <span className="inline-flex rounded-full border border-zinc-800 px-3 py-1 text-xs text-zinc-400">
                            Incident management, built with Laravel for Go
                        </span>
                        <h1 className="mt-6 text-4xl font-semibold tracking-tight text-white sm:text-6xl">
                            Ship calmly.
                            <br />
                            Handle incidents like a pro.
                        </h1>
                        <p className="mt-6 max-w-xl text-lg leading-relaxed text-zinc-400">
                            Pulse gives your team a shared cockpit for outages: report, triage, assign and resolve, with live updates and a complete audit trail.
                        </p>
                        <div className="mt-8 flex flex-wrap items-center gap-3">
                            <Link href="/register" className="rounded-lg bg-red-500 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-red-400">
                                Create your team
                            </Link>
                            <Link href="/login" className="rounded-lg border border-zinc-800 px-5 py-2.5 text-sm text-zinc-300 transition hover:bg-zinc-900">
                                I already have an account
                            </Link>
                        </div>
                        <p className="mt-4 text-xs text-zinc-500">Demo: test@example.com · password</p>
                    </div>
                </section>

                <section className="border-t border-zinc-800/60">
                    <div className="mx-auto grid max-w-6xl gap-4 px-6 py-16 sm:grid-cols-2">
                        {features.map((feature) => (
                            <div key={feature.title} className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-6">
                                <h2 className="font-medium text-zinc-100">{feature.title}</h2>
                                <p className="mt-2 text-sm leading-relaxed text-zinc-400">{feature.body}</p>
                            </div>
                        ))}
                    </div>
                </section>
            </main>

            <footer className="border-t border-zinc-800/60 py-8 text-center text-xs text-zinc-600">
                Pulse · Laravel for Go · {new Date().getFullYear()}
            </footer>
        </div>
    );
}
