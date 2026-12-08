import { Form, Link } from '@inertiajs/react';
import { Copy, Eye, EyeOff, FileText, Paperclip, Plus, Trash2, X } from 'lucide-react';

import ConfirmButton from '../../components/ConfirmButton';
import { useMemo } from 'react';

import { Avatar, formatDate, SeverityBadge, StatusBadge } from '../../components/ui';
import { BackLink } from '../../components/page';
import AppLayout from '../../layouts/AppLayout';
import type { Activity, Attachment, Comment, Incident, TeamMember } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    incident: Incident;
    comments: Comment[];
    activities: Activity[];
    members: TeamMember[];
    canEdit: boolean;
    canAssign: boolean;
    allowed: string[];
    attachments: Attachment[];
    watching: boolean;
    watchers: number;
    candidates: Incident[];
}

type TimelineItem = {
    id: string;
    kind: 'comment' | 'activity';
    user?: { name: string };
    body: string;
    created_at: string;
};

export default function Show({
    incident,
    comments,
    activities,
    members,
    canEdit,
    canAssign,
    allowed,
    attachments,
    watching,
    watchers,
    candidates,
}: Props) {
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

                    <div className="mt-4 flex flex-wrap items-center gap-1.5">
                        {(incident.tags ?? []).map((tag) => (
                            <span
                                key={tag.id}
                                className="inline-flex items-center gap-1 rounded-full bg-zinc-800 px-2 py-0.5 text-xs text-zinc-300"
                            >
                                #{tag.tag}
                                <Form action={`/incident-tags/${tag.id}`} method="delete">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            aria-label={`Remove tag ${tag.tag}`}
                                            className="text-zinc-500 transition hover:text-red-300"
                                        >
                                            <X className="size-3" />
                                        </button>
                                    )}
                                </Form>
                            </span>
                        ))}
                        <Form
                            action={`/incidents/${incident.id}/tags`}
                            method="post"
                            className="flex items-center gap-1"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <input
                                        name="tag"
                                        placeholder="add-tag"
                                        aria-label="Add a tag"
                                        className="w-24 rounded-full border border-zinc-800 bg-zinc-900 px-2 py-0.5 text-xs text-zinc-300 outline-none transition focus:border-zinc-600"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        aria-label="Add tag"
                                        className="text-zinc-500 transition hover:text-zinc-200"
                                    >
                                        <Plus className="size-3.5" />
                                    </button>
                                    {errors.tag && <span className="text-xs text-red-400">{errors.tag}</span>}
                                </>
                            )}
                        </Form>
                    </div>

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
                        <Form action={`/incidents/${incident.id}/watchers`} method={watching ? 'delete' : 'post'}>
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className={`inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-sm transition ${
                                        watching
                                            ? 'border-amber-500/40 bg-amber-500/10 text-amber-300 hover:bg-amber-500/20'
                                            : 'border-zinc-700 text-zinc-300 hover:bg-zinc-800'
                                    }`}
                                >
                                    {watching ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
                                    {watching ? 'Unwatch' : 'Watch'}
                                    {watchers > 0 && <span className="text-xs text-zinc-500">({watchers})</span>}
                                </button>
                            )}
                        </Form>
                        {canEdit && (
                            <>
                                <Link
                                    href={`/incidents/${incident.id}/edit`}
                                    className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800"
                                >
                                    Edit
                                </Link>
                                <Form action={`/incidents/${incident.id}`} method="delete">
                                    {() => (
                                        <ConfirmButton
                                            confirmLabel="Yes, delete"
                                            className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-1.5 text-sm text-red-300 transition hover:bg-red-500/20"
                                        >
                                            Delete
                                        </ConfirmButton>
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

                {incident.duplicate_of_id && (
                    <div className="mt-4 flex flex-wrap items-center gap-2 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-sm text-amber-300">
                        <Copy className="size-3.5" />
                        Duplicate of{' '}
                        <Link
                            href={`/incidents/${incident.duplicate_of_id}`}
                            className="font-medium underline underline-offset-4"
                        >
                            INC-{String(incident.duplicate_of_id).padStart(4, '0')}
                        </Link>
                        {canEdit && (
                            <Form action={`/incidents/${incident.id}/duplicates`} method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="ml-auto text-xs text-amber-400/80 underline underline-offset-4 hover:text-amber-200"
                                    >
                                        Unlink
                                    </button>
                                )}
                            </Form>
                        )}
                    </div>
                )}

                {canEdit && !incident.duplicate_of_id && candidates.length > 0 && (
                    <details className="mt-4 rounded-xl border border-zinc-800 bg-zinc-900/40 p-4">
                        <summary className="cursor-pointer text-sm font-semibold uppercase tracking-wide text-zinc-500">
                            Mark as duplicate
                        </summary>
                        <Form
                            action={`/incidents/${incident.id}/duplicates`}
                            method="post"
                            className="mt-3 flex flex-wrap items-end gap-2"
                        >
                            {({ processing, errors }) => (
                                <>
                                    <select
                                        name="duplicate_of_id"
                                        aria-label="Original incident"
                                        className="min-w-0 flex-1 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-300"
                                    >
                                        {candidates.map((candidate) => (
                                            <option key={candidate.id} value={candidate.id}>
                                                INC-{String(candidate.id).padStart(4, '0')} · {candidate.title}
                                            </option>
                                        ))}
                                    </select>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                                    >
                                        Link & resolve
                                    </button>
                                    {errors.duplicate_of_id && (
                                        <span className="text-xs text-red-400">{errors.duplicate_of_id}</span>
                                    )}
                                </>
                            )}
                        </Form>
                    </details>
                )}

                {(incident.postmortem || canEdit) && (
                    <section className="mt-4 rounded-xl border border-zinc-800 bg-zinc-900/40 p-4">
                        <h2 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-zinc-500">
                            <FileText className="size-4" />
                            Postmortem
                        </h2>
                        {incident.postmortem && (
                            <div className="mt-3 whitespace-pre-wrap rounded-lg bg-zinc-950/60 p-3 text-sm leading-relaxed text-zinc-300">
                                {incident.postmortem}
                            </div>
                        )}
                        {canEdit && (
                            <Form
                                action={`/incidents/${incident.id}/postmortem`}
                                method="put"
                                className="mt-3 space-y-2"
                            >
                                {({ processing, errors }) => (
                                    <>
                                        <textarea
                                            name="body"
                                            rows={5}
                                            defaultValue={incident.postmortem ?? ''}
                                            placeholder="What happened, impact, root cause, what we will change…"
                                            aria-label="Postmortem notes"
                                            className="w-full resize-y rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-200 outline-none transition focus:border-zinc-600"
                                        />
                                        {errors.body && <p className="text-xs text-red-400">{errors.body}</p>}
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                                        >
                                            Save postmortem
                                        </button>
                                    </>
                                )}
                            </Form>
                        )}
                    </section>
                )}

                <section className="mt-6 rounded-xl border border-zinc-800 bg-zinc-900/40 p-4">
                    <h2 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-zinc-500">
                        <Paperclip className="size-4" />
                        Attachments ({attachments.length})
                    </h2>
                    <ul className="mt-3 divide-y divide-zinc-800">
                        {attachments.map((attachment) => (
                            <li key={attachment.id} className="flex items-center gap-3 py-2">
                                <Paperclip className="size-3.5 shrink-0 text-zinc-600" />
                                <div className="min-w-0 flex-1">
                                    <a
                                        href={`/attachments/${attachment.id}`}
                                        className="block truncate text-sm text-zinc-200 hover:text-white"
                                    >
                                        {attachment.name}
                                    </a>
                                    <div className="text-xs text-zinc-500">
                                        {Math.max(1, Math.round(attachment.size / 1024))} KB ·{' '}
                                        {attachment.user?.name ?? 'someone'}
                                    </div>
                                </div>
                                {canEdit && (
                                    <Form action={`/attachments/${attachment.id}`} method="delete">
                                        {({ processing }) => (
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                aria-label="Delete attachment"
                                                className="text-zinc-600 transition hover:text-red-300"
                                            >
                                                <Trash2 className="size-3.5" />
                                            </button>
                                        )}
                                    </Form>
                                )}
                            </li>
                        ))}
                        {attachments.length === 0 && (
                            <li className="py-2 text-sm text-zinc-500">
                                No files yet. Logs, screenshots and exports are welcome.
                            </li>
                        )}
                    </ul>
                    <Form
                        action={`/incidents/${incident.id}/attachments`}
                        method="post"
                        className="mt-3 flex flex-wrap items-center gap-2"
                    >
                        {({ processing, errors }) => (
                            <>
                                <input
                                    type="file"
                                    name="file"
                                    aria-label="Attachment file"
                                    className="text-sm text-zinc-400 file:mr-3 file:rounded-lg file:border-0 file:bg-zinc-800 file:px-3 file:py-1.5 file:text-sm file:text-zinc-200"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                                >
                                    Attach
                                </button>
                                {errors.file && <span className="text-xs text-red-400">{errors.file}</span>}
                            </>
                        )}
                    </Form>
                </section>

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
