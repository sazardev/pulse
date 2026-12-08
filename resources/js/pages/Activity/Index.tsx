import { Link } from '@inertiajs/react';
import { History, Radio } from 'lucide-react';

import { Avatar, formatDate } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Activity } from '../../types';

interface Props {
    activities: Activity[];
}

const tones: Record<string, string> = {
    created: 'bg-red-500/15 text-red-400 ring-red-500/30',
    status: 'bg-violet-500/15 text-violet-400 ring-violet-500/30',
    assigned: 'bg-amber-500/15 text-amber-400 ring-amber-500/30',
    commented: 'bg-sky-500/15 text-sky-400 ring-sky-500/30',
    tagged: 'bg-emerald-500/15 text-emerald-400 ring-emerald-500/30',
    untagged: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
    watched: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
    unwatched: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
    attached: 'bg-cyan-500/15 text-cyan-400 ring-cyan-500/30',
    detached: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
};

export default function Index({ activities }: Props) {
    return (
        <AppLayout>
            <div className="mx-auto max-w-3xl">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight text-white">Activity</h1>
                        <p className="mt-1 text-sm text-zinc-400">
                            Every movement in the team, recorded and streamed live.
                        </p>
                    </div>
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-zinc-800 px-2.5 py-1 text-xs text-zinc-400">
                        <Radio className="size-3 text-emerald-400" />
                        live
                    </span>
                </div>

                <ul className="mt-6 space-y-0">
                    {activities.length === 0 && (
                        <li className="rounded-xl border border-zinc-800 px-4 py-10 text-center text-sm text-zinc-500">
                            No movements recorded yet.
                        </li>
                    )}
                    {activities.map((entry, index) => (
                        <li key={entry.id} className="relative flex gap-3 pb-4">
                            {index < activities.length - 1 && (
                                <span className="absolute left-3.5 top-8 h-full w-px bg-zinc-800" aria-hidden />
                            )}
                            <Avatar name={entry.user?.name ?? '?'} path={entry.user?.avatar_path} />
                            <div className="min-w-0 flex-1 rounded-lg border border-zinc-800 bg-zinc-900/40 px-3 py-2">
                                <div className="flex flex-wrap items-center gap-2 text-xs text-zinc-500">
                                    <span className="font-medium text-zinc-300">
                                        {entry.user?.name ?? `user #${entry.user_id}`}
                                    </span>
                                    <span
                                        className={`rounded-full px-1.5 py-0.5 text-[10px] font-medium ring-1 ring-inset ${tones[entry.action] ?? 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30'}`}
                                    >
                                        {entry.action}
                                    </span>
                                    <span>· {formatDate(entry.created_at)}</span>
                                </div>
                                <div className="mt-1 text-sm text-zinc-300">{entry.description}</div>
                                <Link
                                    href={`/incidents/${entry.incident_id}`}
                                    className="mt-0.5 inline-block font-mono text-[11px] text-zinc-500 transition hover:text-zinc-300"
                                >
                                    INC-{String(entry.incident_id).padStart(4, '0')} →
                                </Link>
                            </div>
                        </li>
                    ))}
                </ul>

                {activities.length > 0 && (
                    <p className="mt-2 flex items-center justify-center gap-1.5 text-xs text-zinc-600">
                        <History className="size-3" />
                        Showing the latest {activities.length} movements.
                    </p>
                )}
            </div>
        </AppLayout>
    );
}
