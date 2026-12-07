import { Link } from '@inertiajs/react';

import { RoleBadge } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Team, TeamMember } from '../../types';

interface Props {
    memberships: TeamMember[];
    currentTeam: Team;
}

export default function Index({ memberships, currentTeam }: Props) {
    return (
        <AppLayout>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Teams</h1>
                    <p className="mt-1 text-sm text-zinc-400">Switch between your teams or create a new one.</p>
                </div>
                <Link
                    href="/teams/create"
                    className="rounded-lg bg-red-500 px-3 py-2 text-sm font-medium text-white transition hover:bg-red-400"
                >
                    New team
                </Link>
            </div>

            <ul className="mt-6 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                {memberships.map((membership) => (
                    <li key={membership.id} className="flex items-center gap-4 bg-zinc-900/40 px-4 py-3">
                        <div className="min-w-0 flex-1">
                            <div className="truncate font-medium text-zinc-100">{membership.team?.name}</div>
                            <div className="text-xs text-zinc-500">{membership.team?.slug}</div>
                        </div>
                        <RoleBadge role={membership.role} />
                        {membership.team?.id === currentTeam.id ? (
                            <span className="text-xs text-emerald-400">Current</span>
                        ) : (
                            <Link
                                href={`/teams/${membership.team?.id}/switch`}
                                method="post"
                                as="button"
                                className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800"
                            >
                                Switch
                            </Link>
                        )}
                    </li>
                ))}
            </ul>
        </AppLayout>
    );
}
