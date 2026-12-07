import { Form } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass } from '../../components/form';

interface Props {
    token: string;
    email: string;
    role: string;
    teamName: string;
    inviterName: string;
    expired: boolean;
    matchesUser: boolean;
}

export default function Show({ token, email, role, teamName, inviterName, expired, matchesUser }: Props) {
    return (
        <AuthLayout title={`Join ${teamName}`} subtitle={`${inviterName} invited you as ${role}.`}>
            <p className="text-sm text-zinc-400">
                This invitation was sent to <span className="text-zinc-200">{email}</span>.
            </p>

            {expired && (
                <p className="mt-3 rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-2 text-sm text-red-300">
                    This invitation has expired.
                </p>
            )}

            {!expired && !matchesUser && (
                <p className="mt-3 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-sm text-amber-300">
                    This invitation belongs to another email address. Log in with that account to accept it.
                </p>
            )}

            {!expired && matchesUser && (
                <div className="mt-4 space-y-2">
                    <Form action={`/invitations/${token}`} method="post">
                        {({ processing }) => (
                            <button type="submit" disabled={processing} className={buttonClass}>
                                Accept invitation
                            </button>
                        )}
                    </Form>
                    <Form action={`/invitations/${token}`} method="delete">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg border border-zinc-800 px-3 py-2 text-sm text-zinc-400 transition hover:bg-zinc-900"
                            >
                                Decline
                            </button>
                        )}
                    </Form>
                </div>
            )}
        </AuthLayout>
    );
}
