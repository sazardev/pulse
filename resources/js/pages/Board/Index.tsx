import { Link } from '@inertiajs/react';
import { AlertTriangle, Clock } from 'lucide-react';

import { formatDay, SeverityBadge } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Incident } from '../../types';

interface Column {
    status: string;
    incidents: Incident[];
}

interface Props {
    columns: Column[];
}

const accents: Record<string, string> = {
    open: 'border-t-red-500/60',
    acknowledged: 'border-t-amber-500/60',
    investigating: 'border-t-violet-500/60',
    resolved: 'border-t-emerald-500/60',
    closed: 'border-t-zinc-600/60',
};

export default function Index({ columns }: Props) {
    const total = columns.reduce((sum, column) => sum + column.incidents.length, 0);

    return (
        <AppLayout>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Board</h1>
                    <p className="mt-1 text-sm text-zinc-400">{total} incidents across the lifecycle.</p>
                </div>
                <div className="flex gap-2 text-sm">
                    <Link
                        href="/backlog"
                        className="rounded-lg border border-zinc-700 px-3 py-2 text-zinc-300 transition hover:bg-zinc-800"
                    >
                        Backlog
                    </Link>
                    <Link
                        href="/incidents/create"
                        className="rounded-lg bg-red-500 px-3 py-2 font-medium text-white transition hover:bg-red-400"
                    >
                        Report incident
                    </Link>
                </div>
            </div>

            <div className="mt-6 grid gap-3 overflow-x-auto pb-2 lg:grid-cols-5">
                {columns.map((column) => (
                    <section
                        key={column.status}
                        className={`min-w-56 rounded-xl border border-t-2 border-zinc-800 bg-zinc-900/30 ${accents[column.status] ?? ''}`}
                        aria-label={`${column.status} incidents`}
                    >
                        <header className="flex items-center justify-between px-3 py-2 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                            <span className="capitalize">{column.status}</span>
                            <span className="rounded-full bg-zinc-800 px-1.5 text-zinc-400">
                                {column.incidents.length}
                            </span>
                        </header>
                        <ul className="space-y-2 px-2 pb-2">
                            {column.incidents.map((incident) => (
                                <li key={incident.id}>
                                    <Link
                                        href={`/incidents/${incident.id}`}
                                        className="block rounded-lg border border-zinc-800 bg-zinc-900/60 p-2.5 transition hover:border-zinc-700 hover:bg-zinc-900"
                                    >
                                        <div className="flex items-center justify-between gap-1">
                                            <span className="font-mono text-[10px] text-zinc-500">
                                                INC-{String(incident.id).padStart(4, '0')}
                                            </span>
                                            <SeverityBadge severity={incident.severity} />
                                        </div>
                                        <p className="mt-1 line-clamp-2 text-sm text-zinc-200">{incident.title}</p>
                                        <div className="mt-2 flex flex-wrap gap-1">
                                            {incident.tags?.map((tag) => (
                                                <span
                                                    key={tag.id}
                                                    className="rounded bg-zinc-800 px-1.5 text-[10px] text-zinc-400"
                                                >
                                                    #{tag.tag}
                                                </span>
                                            ))}
                                        </div>
                                        <div className="mt-2 flex items-center justify-between text-[11px] text-zinc-500">
                                            <span>{incident.assignee?.name ?? 'Unassigned'}</span>
                                            <span className="flex items-center gap-1">
                                                {incident.sla_due_at && new Date(incident.sla_due_at) < new Date() ? (
                                                    <>
                                                        <AlertTriangle className="size-3 text-red-400" />
                                                        <span className="text-red-400">SLA</span>
                                                    </>
                                                ) : (
                                                    <>
                                                        <Clock className="size-3" />
                                                        {formatDay(incident.created_at)}
                                                    </>
                                                )}
                                            </span>
                                        </div>
                                    </Link>
                                </li>
                            ))}
                            {column.incidents.length === 0 && (
                                <li className="px-2 py-6 text-center text-xs text-zinc-600">Empty</li>
                            )}
                        </ul>
                    </section>
                ))}
            </div>
        </AppLayout>
    );
}
