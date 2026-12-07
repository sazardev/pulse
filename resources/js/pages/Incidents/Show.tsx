import { Form, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { Avatar, formatDate, SeverityBadge, StatusBadge } from '../../components/ui';
import { BackLink } from '../../components/page';
import AppLayout from '../../layouts/AppLayout';
import type { Activity, Comment, Incident, TeamMember } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    incident: Incident;
    comments: Comment[];
    activities: Activity[];
    members: TeamMember[];
    canEdit: boolean;
    canAssign: boolean;
    allowed: string[];
}

type TimelineItem = {
    id: string;
    kind: 'comment' | 'activity';
    user?: { name: string };
    body: string;
    created_at: string;
};

export default function Show({ incident, comments, activities, members, canEdit, canAssign, allowed }: Props) {
    const timeline = useMemo<TimelineItem[]>(() => {
        const items: TimelineItem[] = [
            ...comments.map((comment) => ({
                id: `comment-${comment.id}`,
                kind: 'comment' as const,
                user: comment.user,
                body: comment.body,
                created_at: comment.created_at,
            })),
            ...activities.map((activity) => ({
                id: `activity-${activity.id}`,
                kind: 'activity' as const,
                user: activity.user,
                body: activity.description,
                created_at: activity.created_at,
            })),
        ];

        return items.sort((a, b) => a.created_at.localeCompare(b.created_at));
    }, [comments, activities]);

    return (
        <AppLayout>
            <div className="mx-auto max-w-3xl">
                <BackLink href="/app">Back to incidents</BackLink>

                <div className="mt-4 rounded-xl border border-zinc-800 bg-zinc-900/40 p-6">
                    <div className="flex flex-wrap items-center gap-2">
                        <SeverityBadge severity={incident.severity} />
                        <StatusBadge status={incident.status} />
                        {incident.assignee && (
                            <span className="text-xs text-zinc-500">
                                assigned to <span className="text-zinc-300">{incident.assignee.name}</span>
                            </span>
                        )}
                    </div>
                    <h1 className="mt-3 text-2xl font-semibold tracking-tight text-white">
                        <span className="mr-2 font-mono text-base text-zinc-500">
                            INC-{String(incident.id).padStart(4, '0')}
                        </span>
                        {incident.title}
                    </h1>
                    <p className="mt-1 text-xs text-zinc-500">
                        Reported by {incident.user?.name ?? `user #${incident.user_id}`} ·{' '}
                        {formatDate(incident.created_at)}
                        {incident.sla_due_at && <> · SLA due {formatDate(incident.sla_due_at)}</>}
                    </p>
                    {incident.acknowledged_at && (
                        <p className="text-xs text-zinc-500">Acknowledged {formatDate(incident.acknowledged_at)}</p>
                    )}
                    {incident.resolved_at && (
                        <p className="text-xs text-zinc-500">Resolved {formatDate(incident.resolved_at)}</p>
                    )}
                    {incident.closed_at && (
                        <p className="text-xs text-zinc-500">Closed {formatDate(incident.closed_at)}</p>
                    )}

                    <p className="mt-4 whitespace-pre-wrap text-sm leading-relaxed text-zinc-300">
                        {incident.description}
                    </p>

                    <div className="mt-6 flex flex-wrap items-center gap-2">
                        {allowed.map((status) => (
                            <Form key={status} action={`/incidents/${incident.id}/status`} method="post">
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="status" value={status} />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-zinc-700 bg-zinc-900 px-3 py-1.5 text-sm capitalize text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                                        >
                                            {status === 'open' ? 'Reopen' : `Mark ${status}`}
                                        </button>
                                    </>
                                )}
                            </Form>
                        ))}
                        {canEdit && (
                            <>
                                <Link
                                    href={`/incidents/${incident.id}/edit`}
                                    className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800"
                                >
                                    Edit
                                </Link>
                                <Form action={`/incidents/${incident.id}`} method="delete">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-1.5 text-sm text-red-300 transition hover:bg-red-500/20 disabled:opacity-50"
                                        >
                                            Delete
                                        </button>
                                    )}
                                </Form>
                            </>
                        )}
                    </div>

                    {canAssign && (
                        <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-zinc-800 pt-4">
                            <Form
                                action={`/incidents/${incident.id}/assignments`}
                                method="post"
                                className="flex items-center gap-2"
                            >
                                {({ processing, errors }) => (
                                    <>
                                        <select
                                            name="assignee_id"
                                            className="rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-sm text-zinc-300"
                                        >
                                            <option value="">Assign to…</option>
                                            {members.map((member) => (
                                                <option key={member.id} value={member.user_id}>
                                                    {member.user?.name}
                                                </option>
                                            ))}
                                        </select>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="text-sm text-zinc-400 hover:text-zinc-200"
                                        >
                                            Assign
                                        </button>
                                        {errors.assignee_id && (
                                            <span className="text-xs text-red-400">{errors.assignee_id}</span>
                                        )}
                                    </>
                                )}
                            </Form>
                            {incident.assignee && (
                                <Form action={`/incidents/${incident.id}/assignments`} method="delete">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="text-xs text-zinc-500 hover:text-zinc-300"
                                        >
                                            Unassign
                                        </button>
                                    )}
                                </Form>
                            )}
                        </div>
                    )}
                </div>

                <h2 className="mt-8 text-sm font-semibold uppercase tracking-wide text-zinc-500">Timeline</h2>
                <ul className="mt-3 space-y-3">
                    {timeline.map((item) => (
                        <li
                            key={item.id}
                            className={`flex gap-3 rounded-lg border p-3 ${item.kind === 'comment' ? 'border-zinc-800 bg-zinc-900/40' : 'border-transparent'}`}
                        >
                            <Avatar name={item.user?.name ?? '?'} />
                            <div className="min-w-0">
                                <div className="text-xs text-zinc-500">
                                    <span className="font-medium text-zinc-300">{item.user?.name ?? 'Someone'}</span>
                                    {item.kind === 'comment' ? ' commented' : ''} · {formatDate(item.created_at)}
                                </div>
                                <p
                                    className={`mt-1 text-sm ${item.kind === 'comment' ? 'whitespace-pre-wrap text-zinc-300' : 'text-zinc-500'}`}
                                >
                                    {item.body}
                                </p>
                            </div>
                        </li>
                    ))}
                    {timeline.length === 0 && <li className="text-sm text-zinc-500">No updates yet.</li>}
                </ul>

                <Form action={`/incidents/${incident.id}/comments`} method="post" className="mt-4">
                    {({ processing, errors }) => (
                        <>
                            <textarea
                                name="body"
                                rows={3}
                                placeholder="Add an update for the team…"
                                className="w-full resize-y rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none transition focus:border-zinc-600"
                            />
                            {errors.body && <span className="mt-1 block text-xs text-red-400">{errors.body}</span>}
                            <button
                                type="submit"
                                disabled={processing}
                                className="mt-2 rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                            >
                                Post update
                            </button>
                        </>
                    )}
                </Form>

                <div className="hidden">
                    <Field label="unused">
                        <input className={inputClass} />
                    </Field>
                    <span className={buttonClass} />
                </div>
            </div>
        </AppLayout>
    );
}
