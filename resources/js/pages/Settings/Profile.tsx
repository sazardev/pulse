import { Form } from '@inertiajs/react';

import { Avatar } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { User } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    user: User;
}

export default function Profile({ user }: Props) {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl space-y-8">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Profile</h1>
                    <p className="mt-1 text-sm text-zinc-400">
                        Your name, handle, photo and email. Changing the email requires verifying it again.
                    </p>
                </div>

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Photo</h2>
                    <div className="mt-3 flex flex-wrap items-center gap-5">
                        <Avatar name={user.name} path={user.avatar_path} size="size-16 text-xl" />
                        <div className="space-y-2">
                            <Form action="/settings/avatar" method="post" className="flex flex-wrap items-center gap-2">
                                {({ processing, errors }) => (
                                    <>
                                        <input
                                            type="file"
                                            name="avatar"
                                            accept="image/png,image/jpeg,image/webp,image/gif"
                                            className="text-sm text-zinc-400 file:mr-3 file:rounded-lg file:border-0 file:bg-zinc-800 file:px-3 file:py-1.5 file:text-sm file:text-zinc-200"
                                        />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                                        >
                                            Upload
                                        </button>
                                        {errors.avatar && <span className="text-xs text-red-400">{errors.avatar}</span>}
                                    </>
                                )}
                            </Form>
                            {user.avatar_path && (
                                <Form action="/settings/avatar" method="delete">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="text-xs text-zinc-500 hover:text-red-300"
                                        >
                                            Remove photo
                                        </button>
                                    )}
                                </Form>
                            )}
                        </div>
                    </div>
                </section>

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Account details</h2>
                    <Form action="/settings/profile" method="put" className="mt-3 space-y-4">
                        {({ processing, errors }) => (
                            <>
                                <Field label="Name" error={errors.name}>
                                    <input name="name" defaultValue={user.name} className={inputClass} />
                                </Field>
                                <Field label="Username (for @mentions)" error={errors.username}>
                                    <div className="flex items-center gap-2">
                                        <span className="text-zinc-500">@</span>
                                        <input
                                            name="username"
                                            defaultValue={user.username ?? ''}
                                            placeholder="your-handle"
                                            className={inputClass}
                                        />
                                    </div>
                                </Field>
                                <Field label="Email" error={errors.email}>
                                    <input type="email" name="email" defaultValue={user.email} className={inputClass} />
                                </Field>
                                <div className="flex items-center gap-3">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className={`${buttonClass} w-auto px-4`}
                                    >
                                        Save
                                    </button>
                                    {user.email_verified_at ? (
                                        <span className="text-xs text-emerald-400">Email verified</span>
                                    ) : (
                                        <span className="text-xs text-amber-400">Email not verified</span>
                                    )}
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </AppLayout>
    );
}
