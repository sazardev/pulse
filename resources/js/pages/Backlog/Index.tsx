import { Form, Link } from '@inertiajs/react';
import { AlertTriangle, Clock } from 'lucide-react';

import { formatDay, SeverityBadge, StatusBadge } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Incident } from '../../types';

interface Props {
    incidents: Incident[];
}

export default function Index({ incidents }: Props) {
    return (
        <AppLayout>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Backlog</h1>
                    <p className="mt-1 text-sm text-zinc-400">
                        Every unresolved incident, most urgent first: severity, then SLA deadline.
                    </p>
                </div>
                <div className="flex gap-2 text-sm">
                    <Link
                        href="/board"
                        className="rounded-lg border border-zinc-700 px-3 py-2 text-zinc-300 transition hover:bg-zinc-800"
                    >
                        Board
                    </Link>
                    <Link
                        href="/incidents/create"
                        className="rounded-lg bg-red-500 px-3 py-2 font-medium text-white transition hover:bg-red-400"
                    >
                        Report incident
                    </Link>
                </div>
            </div>

            <ol className="mt-6 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                {incidents.length === 0 && (
                    <li className="px-4 py-10 text-center text-sm text-zinc-500">
                        The backlog is empty. Enjoy the calm.
                    </li>
                )}
                {incidents.map((incident, index) => {
                    const overdue = incident.sla_due_at !== null && new Date(incident.sla_due_at) < new Date();

                    return (
                        <li key={incident.id} className="flex flex-wrap items-center gap-3 bg-zinc-900/40 px-4 py-3">
                            <span className="w-6 font-mono text-xs text-zinc-600">
                                {String(index + 1).padStart(2, '0')}
                            </span>
                            <div className="min-w-0 flex-1">
                                <Link
                                    href={`/incidents/${incident.id}`}
                                    className="block truncate font-medium text-zinc-100 hover:text-white"
                                >
                                    <span className="mr-2 font-mono text-xs text-zinc-500">
                                        INC-{String(incident.id).padStart(4, '0')}
                                    </span>
                                    {incident.title}
                                </Link>
                                <div className="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-zinc-500">
                                    <span>{incident.assignee?.name ?? 'Unassigned'}</span>
                                    <span>·</span>
                                    <span className="inline-flex items-center gap-1">
                                        <Clock className="size-3" />
                                        {formatDay(incident.created_at)}
                                    </span>
                                    {incident.sla_due_at && (
                                        <span
                                            className={`inline-flex items-center gap-1 ${overdue ? 'text-red-400' : ''}`}
                                        >
                                            <AlertTriangle className="size-3" />
                                            SLA {overdue ? 'breached' : formatDay(incident.sla_due_at)}
                                        </span>
                                    )}
                                    {incident.tags?.map((tag) => (
                                        <span key={tag.id} className="rounded bg-zinc-800 px-1.5">
                                            #{tag.tag}
                                        </span>
                                    ))}
                                </div>
                            </div>
                            <SeverityBadge severity={incident.severity} />
                            <StatusBadge status={incident.status} />
                            <div className="flex items-center gap-1">
                                {incident.status === 'open' && (
                                    <Form action={`/incidents/${incident.id}/status`} method="post">
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="status" value="acknowledged" />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded border border-zinc-700 px-2 py-1 text-xs text-zinc-300 transition hover:bg-zinc-800"
                                                >
                                                    Ack
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                )}
                                <Form action={`/incidents/${incident.id}/status`} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input type="hidden" name="status" value="resolved" />
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded border border-emerald-500/40 px-2 py-1 text-xs text-emerald-300 transition hover:bg-emerald-500/10"
                                            >
                                                Resolve
                                            </button>
                                        </>
                                    )}
                                </Form>
                            </div>
                        </li>
                    );
                })}
            </ol>
        </AppLayout>
    );
}
