import { Form, Link } from '@inertiajs/react';
import { Download } from 'lucide-react';

import { formatDate, SeverityBadge, StatusBadge } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { DailyCount, Incident, Paginated } from '../../types';

interface Filters {
    status: string;
    severity: string;
    search: string;
    tag: string;
}

interface Props {
    incidents: Paginated<Incident>;
    filters: Filters;
    stats: Record<string, number>;
    severities: string[];
    statuses: string[];
    mttr: number;
    daily: DailyCount[];
}

function pageUrl(page: number): string {
    const params = new URLSearchParams(window.location.search);
    params.set('page', String(page));

    return `${window.location.pathname}?${params.toString()}`;
}

function Pagination({ paginator }: { paginator: Paginated<unknown> }) {
    if (paginator.last_page <= 1) return null;

    return (
        <div className="mt-4 flex items-center justify-between text-sm text-zinc-500">
            <span>
                {paginator.from}–{paginator.to} of {paginator.total}
            </span>
            <div className="flex items-center gap-2">
                {paginator.prev_page_url && (
                    <Link
                        href={pageUrl(paginator.current_page - 1)}
                        className="rounded-lg border border-zinc-800 px-3 py-1.5 transition hover:bg-zinc-900"
                    >
                        Previous
                    </Link>
                )}
                <span>
                    {paginator.current_page} / {paginator.last_page}
                </span>
                {paginator.next_page_url && (
                    <Link
                        href={pageUrl(paginator.current_page + 1)}
                        className="rounded-lg border border-zinc-800 px-3 py-1.5 transition hover:bg-zinc-900"
                    >
                        Next
                    </Link>
                )}
            </div>
        </div>
    );
}

export default function Index({ incidents, filters, stats, severities, statuses, mttr, daily }: Props) {
    return (
        <AppLayout>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Incidents</h1>
                    <p className="mt-1 text-sm text-zinc-400">Everything your team is dealing with right now.</p>
                </div>
                <div className="flex gap-2">
                    <a
                        href={`/incidents/export${window.location.search}`}
                        className="inline-flex items-center gap-2 rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 transition hover:bg-zinc-800"
                    >
                        <Download className="size-4" />
                        CSV
                    </a>
                    <Link
                        href="/incidents/create"
                        className="rounded-lg bg-red-500 px-3 py-2 text-sm font-medium text-white transition hover:bg-red-400"
                    >
                        Report incident
                    </Link>
                </div>
            </div>

            <div className="mt-6 grid gap-3 sm:grid-cols-3 lg:grid-cols-5">
                {statuses.map((status) => (
                    <div key={status} className="rounded-xl border border-zinc-800 bg-zinc-900/50 p-4">
                        <div className="text-xs capitalize text-zinc-500">{status}</div>
                        <div className="mt-1 text-2xl font-semibold text-white">{stats[status] ?? 0}</div>
                    </div>
                ))}
            </div>

            <div className="mt-4 grid gap-3 lg:grid-cols-[1fr_2fr]">
                <div className="rounded-xl border border-zinc-800 bg-zinc-900/50 p-4">
                    <div className="text-xs text-zinc-500">Mean time to resolve</div>
                    <div className="mt-1 text-2xl font-semibold text-white">
                        {mttr > 0 ? `${mttr.toFixed(1)}h` : '—'}
                    </div>
                </div>
                <div className="rounded-xl border border-zinc-800 bg-zinc-900/50 p-4">
                    <div className="text-xs text-zinc-500">Incidents reported · last 14 days</div>
                    <div className="mt-3 flex h-16 items-end gap-1">
                        {daily.map((entry) => {
                            const max = Math.max(...daily.map((item) => item.count), 1);
                            return (
                                <div
                                    key={entry.day}
                                    title={`${entry.day}: ${entry.count}`}
                                    className="flex-1 rounded-sm bg-red-500/60 transition hover:bg-red-400"
                                    style={{ height: `${Math.max(4, (entry.count / max) * 100)}%` }}
                                />
                            );
                        })}
                    </div>
                </div>
            </div>

            <Form action="/app" method="get" className="mt-6 flex flex-wrap items-center gap-2">
                <input
                    name="search"
                    defaultValue={filters.search}
                    placeholder="Search incidents…"
                    className="min-w-0 flex-1 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none transition focus:border-zinc-600"
                />
                <select
                    name="status"
                    defaultValue={filters.status}
                    className="rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-300"
                >
                    <option value="">Any status</option>
                    {statuses.map((value) => (
                        <option key={value} value={value}>
                            {value}
                        </option>
                    ))}
                </select>
                <select
                    name="severity"
                    defaultValue={filters.severity}
                    className="rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-300"
                >
                    <option value="">Any severity</option>
                    {severities.map((value) => (
                        <option key={value} value={value}>
                            {value}
                        </option>
                    ))}
                </select>
                <button
                    type="submit"
                    className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 transition hover:bg-zinc-800"
                >
                    Filter
                </button>
            </Form>

            <ul className="mt-6 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                {incidents.data.length === 0 && (
                    <li className="px-4 py-10 text-center text-sm text-zinc-500">
                        No incidents match. Good news, maybe?
                    </li>
                )}
                {incidents.data.map((incident) => (
                    <li key={incident.id} className="bg-zinc-900/40 transition hover:bg-zinc-900">
                        <Link href={`/incidents/${incident.id}`} className="flex items-center gap-4 px-4 py-3">
                            <div className="min-w-0 flex-1">
                                <div className="truncate font-medium text-zinc-100">
                                    <span className="mr-2 font-mono text-xs text-zinc-500">
                                        INC-{String(incident.id).padStart(4, '0')}
                                    </span>
                                    {incident.title}
                                </div>
                                <div className="mt-0.5 text-xs text-zinc-500">
                                    {incident.user?.name ?? `User #${incident.user_id}`} ·{' '}
                                    {formatDate(incident.created_at)}
                                    {incident.assignee && <> · assigned to {incident.assignee.name}</>}
                                </div>
                            </div>
                            <SeverityBadge severity={incident.severity} />
                            <StatusBadge status={incident.status} />
                        </Link>
                    </li>
                ))}
            </ul>

            <Pagination paginator={incidents} />
        </AppLayout>
    );
}
