import { Form, usePage } from '@inertiajs/react';

import { formatDate } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { APIToken, SharedProps } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    tokens: APIToken[];
}

export default function Tokens({ tokens }: Props) {
    const { token } = usePage<SharedProps>().props;

    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl space-y-8">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">API tokens</h1>
                    <p className="mt-1 text-sm text-zinc-400">
                        Use a token as <code className="text-zinc-300">Authorization: Bearer &lt;token&gt;</code>{' '}
                        against <code className="text-zinc-300">/api/incidents</code>.
                    </p>
                </div>

                {typeof token === 'string' && token !== '' && (
                    <div className="rounded-xl border border-amber-500/30 bg-amber-500/10 p-4">
                        <p className="text-sm text-amber-200">Copy your new token now, it won't be shown again:</p>
                        <code className="mt-2 block break-all rounded-lg bg-zinc-950 px-3 py-2 text-sm text-amber-300">
                            {token}
                        </code>
                    </div>
                )}

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Create a token</h2>
                    <Form action="/settings/tokens" method="post" className="mt-3 flex flex-wrap items-end gap-3">
                        {({ processing, errors }) => (
                            <>
                                <div className="min-w-0 flex-1">
                                    <Field label="Name" error={errors.name}>
                                        <input name="name" placeholder="CI deploy" className={inputClass} />
                                    </Field>
                                </div>
                                <button type="submit" disabled={processing} className={`${buttonClass} w-auto px-4`}>
                                    Create token
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="overflow-hidden rounded-xl border border-zinc-800">
                    {tokens.length === 0 && (
                        <div className="px-4 py-8 text-center text-sm text-zinc-500">No tokens yet.</div>
                    )}
                    <ul className="divide-y divide-zinc-800">
                        {tokens.map((apiToken) => (
                            <li key={apiToken.id} className="flex items-center gap-3 bg-zinc-900/40 px-4 py-3">
                                <div className="min-w-0 flex-1">
                                    <div className="truncate text-sm text-zinc-200">{apiToken.name}</div>
                                    <div className="text-xs text-zinc-500">
                                        created {formatDate(apiToken.created_at)} · last used{' '}
                                        {formatDate(apiToken.last_used_at)}
                                    </div>
                                </div>
                                <Form action={`/settings/tokens/${apiToken.id}`} method="delete">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="text-xs text-red-400/80 hover:text-red-300"
                                        >
                                            Revoke
                                        </button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                </section>
            </div>
        </AppLayout>
    );
}
