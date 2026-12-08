import { Form, usePage } from '@inertiajs/react';
import { ExternalLink } from 'lucide-react';

import ConfirmButton from '../../components/ConfirmButton';

import { Avatar, formatDate, RoleBadge } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Invitation, Team, TeamMember } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    team: Team;
    members: TeamMember[];
    invitations: Invitation[];
    role: string;
    canManage: boolean;
    canAssign: boolean;
    canDelete: boolean;
}

export default function Show({ team, members, invitations, role, canManage, canAssign, canDelete }: Props) {
    const { auth } = usePage().props as { auth?: { user?: { email_verified_at: string | null } | null } };

    return (
        <AppLayout>
            <div className="mx-auto max-w-4xl space-y-8">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight text-white">{team.name}</h1>
                        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-zinc-400">
                            {team.slug} · your role: <RoleBadge role={role} />
                            <a
                                href={`/status/${team.slug}`}
                                target="_blank"
                                rel="noreferrer"
                                className="inline-flex items-center gap-1 text-xs text-zinc-500 underline underline-offset-4 transition hover:text-zinc-300"
                            >
                                Public status page
                                <ExternalLink className="size-3" />
                            </a>
                        </p>
                    </div>
                </div>

                {canManage && (
                    <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                        <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Team settings</h2>
                        <Form action="/team" method="put" className="mt-3 flex flex-wrap items-end gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <div className="min-w-0 flex-1">
                                        <Field label="Team name" error={errors.name}>
                                            <input name="name" defaultValue={team.name} className={inputClass} />
                                        </Field>
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className={`${buttonClass} w-auto px-4`}
                                    >
                                        Save
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>
                )}

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">
                        Members ({members.length})
                    </h2>
                    <ul className="mt-3 divide-y divide-zinc-800">
                        {members.map((member) => (
                            <li key={member.id} className="flex flex-wrap items-center gap-3 py-2.5">
                                <Avatar name={member.user?.name ?? '?'} />
                                <div className="min-w-0 flex-1">
                                    <div className="truncate text-sm text-zinc-200">{member.user?.name}</div>
                                    <div className="truncate text-xs text-zinc-500">{member.user?.email}</div>
                                </div>
                                <RoleBadge role={member.role} />
                                {canAssign && member.role !== 'owner' && (
                                    <Form
                                        action={`/team/members/${member.id}`}
                                        method="put"
                                        className="flex items-center gap-2"
                                    >
                                        {({ processing }) => (
                                            <>
                                                <select
                                                    name="role"
                                                    defaultValue={member.role}
                                                    className="rounded-lg border border-zinc-800 bg-zinc-900 px-2 py-1 text-xs text-zinc-300"
                                                >
                                                    <option value="admin">admin</option>
                                                    <option value="member">member</option>
                                                </select>
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="text-xs text-zinc-400 hover:text-zinc-200"
                                                >
                                                    Change
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                )}
                                {canManage && member.role !== 'owner' && (
                                    <Form action={`/team/members/${member.id}`} method="delete">
                                        {({ processing }) => (
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="text-xs text-red-400/80 hover:text-red-300"
                                            >
                                                Remove
                                            </button>
                                        )}
                                    </Form>
                                )}
                            </li>
                        ))}
                    </ul>
                </section>

                {canManage && (
                    <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                        <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Invite someone</h2>
                        {!auth?.user?.email_verified_at && (
                            <p className="mt-2 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-300">
                                Verify your email first.{' '}
                                <a href="/email/verify" className="underline underline-offset-4">
                                    Resend the link
                                </a>
                            </p>
                        )}
                        <Form action="/team/invitations" method="post" className="mt-3 flex flex-wrap items-end gap-3">
                            {({ processing, errors }) => (
                                <>
                                    <div className="min-w-0 flex-1">
                                        <Field label="Email" error={errors.email}>
                                            <input
                                                type="email"
                                                name="email"
                                                placeholder="teammate@example.com"
                                                className={inputClass}
                                            />
                                        </Field>
                                    </div>
                                    <div>
                                        <Field label="Role" error={errors.role}>
                                            <select
                                                name="role"
                                                className="rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-300"
                                            >
                                                <option value="member">member</option>
                                                <option value="admin">admin</option>
                                            </select>
                                        </Field>
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className={`${buttonClass} w-auto px-4`}
                                    >
                                        Send invite
                                    </button>
                                </>
                            )}
                        </Form>

                        {invitations.length > 0 && (
                            <ul className="mt-4 divide-y divide-zinc-800">
                                {invitations.map((invitation) => (
                                    <li key={invitation.id} className="flex items-center gap-3 py-2 text-sm">
                                        <div className="min-w-0 flex-1">
                                            <div className="truncate text-zinc-300">{invitation.email}</div>
                                            <div className="text-xs text-zinc-500">
                                                {invitation.role} · expires {formatDate(invitation.expires_at)}
                                            </div>
                                        </div>
                                        <Form action={`/team/invitations/${invitation.id}`} method="delete">
                                            {({ processing }) => (
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="text-xs text-red-400/80 hover:text-red-300"
                                                >
                                                    Cancel
                                                </button>
                                            )}
                                        </Form>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                )}

                {canDelete && (
                    <section className="rounded-xl border border-red-500/20 bg-red-500/5 p-5">
                        <h2 className="text-sm font-semibold uppercase tracking-wide text-red-400/80">Danger zone</h2>
                        <p className="mt-1 text-sm text-zinc-400">
                            Deleting the team removes its incidents, comments and invitations.
                        </p>
                        <Form action="/team" method="delete" className="mt-3">
                            {() => (
                                <ConfirmButton
                                    confirmLabel="Yes, delete the team"
                                    className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-1.5 text-sm text-red-300 transition hover:bg-red-500/20"
                                >
                                    Delete team
                                </ConfirmButton>
                            )}
                        </Form>
                    </section>
                )}
            </div>
        </AppLayout>
    );
}
