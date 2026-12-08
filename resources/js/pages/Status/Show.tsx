import { Activity, CheckCircle2, Clock, Siren, TriangleAlert, XCircle } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';

import ThemeToggle from '../../components/ThemeToggle';
import { formatDate, SeverityBadge, StatusBadge } from '../../components/ui';

interface PublicIncident {
    number: string;
    title: string;
    status: string;
    severity: string;
    updated_at: string;
}

interface Props {
    teamName: string;
    state: string;
    active: PublicIncident[];
    resolved: PublicIncident[];
}

const states: Record<string, { icon: LucideIcon; label: string; tone: string; ring: string }> = {
    operational: {
        icon: CheckCircle2,
        label: 'All systems operational',
        tone: 'text-emerald-400',
        ring: 'bg-emerald-500/15 ring-emerald-500/30',
    },
    degraded: {
        icon: TriangleAlert,
        label: 'Degraded performance',
        tone: 'text-amber-400',
        ring: 'bg-amber-500/15 ring-amber-500/30',
    },
    outage: {
        icon: XCircle,
        label: 'Active outage',
        tone: 'text-red-400',
        ring: 'bg-red-500/15 ring-red-500/30',
    },
};

export default function Show({ teamName, state, active, resolved }: Props) {
    const current = states[state] ?? states.operational;
    const Icon = current.icon;

    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-200">
            <header className="mx-auto flex max-w-3xl items-center justify-between px-6 py-5">
                <div className="flex items-center gap-2 font-semibold tracking-tight text-white">
                    <span className="flex size-6 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                        <Siren className="size-3.5" />
                    </span>
                    {teamName}
                </div>
                <div className="flex items-center gap-3">
                    <span className="text-xs text-zinc-500">Status page</span>
                    <ThemeToggle />
                </div>
            </header>

            <main className="mx-auto max-w-3xl px-6 pb-20">
                <section className={`mt-6 flex items-center gap-3 rounded-xl p-5 ring-1 ring-inset ${current.ring}`}>
                    <Icon className={`size-6 ${current.tone}`} />
                    <div>
                        <h1 className={`font-medium ${current.tone}`}>{current.label}</h1>
                        <p className="text-xs text-zinc-500">Live view of what {teamName} is working on.</p>
                    </div>
                </section>

                <section className="mt-8">
                    <h2 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-zinc-500">
                        <Activity className="size-4" />
                        Active incidents ({active.length})
                    </h2>
                    <ul className="mt-3 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                        {active.length === 0 && (
                            <li className="px-4 py-8 text-center text-sm text-zinc-500">Nothing open right now.</li>
                        )}
                        {active.map((incident) => (
                            <li
                                key={incident.number}
                                className="flex flex-wrap items-center gap-3 bg-zinc-900/40 px-4 py-3"
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="truncate text-sm text-zinc-200">{incident.title}</div>
                                    <div className="text-xs text-zinc-500">
                                        {incident.number} · updated {formatDate(incident.updated_at)}
                                    </div>
                                </div>
                                <SeverityBadge severity={incident.severity} />
                                <StatusBadge status={incident.status} />
                            </li>
                        ))}
                    </ul>
                </section>

                <section className="mt-8">
                    <h2 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-zinc-500">
                        <Clock className="size-4" />
                        Recently resolved
                    </h2>
                    <ul className="mt-3 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                        {resolved.length === 0 && (
                            <li className="px-4 py-8 text-center text-sm text-zinc-500">No history yet.</li>
                        )}
                        {resolved.map((incident) => (
                            <li
                                key={incident.number}
                                className="flex flex-wrap items-center gap-3 bg-zinc-900/40 px-4 py-3"
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="truncate text-sm text-zinc-300">{incident.title}</div>
                                    <div className="text-xs text-zinc-500">
                                        {incident.number} · {formatDate(incident.updated_at)}
                                    </div>
                                </div>
                                <SeverityBadge severity={incident.severity} />
                                <StatusBadge status={incident.status} />
                            </li>
                        ))}
                    </ul>
                </section>

                <footer className="mt-12 text-center text-xs text-zinc-600">
                    Powered by Pulse · Laravel for Go · Updates on incident resolution
                </footer>
            </main>
        </div>
    );
}
