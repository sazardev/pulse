import { Form } from '@inertiajs/react';

import ConfirmButton from '../../components/ConfirmButton';

import AppLayout from '../../layouts/AppLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

export default function Security() {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl space-y-8">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-white">Security</h1>
                    <p className="mt-1 text-sm text-zinc-400">Password, sessions and account deletion.</p>
                </div>

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Change password</h2>
                    <Form action="/settings/password" method="put" className="mt-3 space-y-4">
                        {({ processing, errors }) => (
                            <>
                                <Field label="Current password" error={errors.current_password}>
                                    <input
                                        type="password"
                                        name="current_password"
                                        autoComplete="current-password"
                                        className={inputClass}
                                    />
                                </Field>
                                <Field label="New password" error={errors.password}>
                                    <input
                                        type="password"
                                        name="password"
                                        autoComplete="new-password"
                                        className={inputClass}
                                    />
                                </Field>
                                <Field label="Confirm new password">
                                    <input
                                        type="password"
                                        name="password_confirmation"
                                        autoComplete="new-password"
                                        className={inputClass}
                                    />
                                </Field>
                                <button type="submit" disabled={processing} className={`${buttonClass} w-auto px-4`}>
                                    Update password
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">Other devices</h2>
                    <p className="mt-1 text-sm text-zinc-400">Confirm your password to log out every other session.</p>
                    <Form action="/settings/sessions" method="delete" className="mt-3 flex flex-wrap items-end gap-3">
                        {({ processing, errors }) => (
                            <>
                                <div className="min-w-0 flex-1">
                                    <Field label="Password" error={errors.password}>
                                        <input
                                            type="password"
                                            name="password"
                                            autoComplete="current-password"
                                            className={inputClass}
                                        />
                                    </Field>
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg border border-zinc-700 px-3 py-2 text-sm text-zinc-300 transition hover:bg-zinc-800"
                                >
                                    Log out other devices
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-xl border border-red-500/20 bg-red-500/5 p-5">
                    <h2 className="text-sm font-semibold uppercase tracking-wide text-red-400/80">Delete account</h2>
                    <p className="mt-1 text-sm text-zinc-400">
                        This removes your account and the teams you own. It cannot be undone.
                    </p>
                    <Form action="/settings/account" method="delete" className="mt-3 flex flex-wrap items-end gap-3">
                        {({ errors }) => (
                            <>
                                <div className="min-w-0 flex-1">
                                    <Field label="Password" error={errors.password}>
                                        <input
                                            type="password"
                                            name="password"
                                            autoComplete="current-password"
                                            className={inputClass}
                                        />
                                    </Field>
                                </div>
                                <ConfirmButton
                                    confirmLabel="Yes, delete my account"
                                    className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300 transition hover:bg-red-500/20"
                                >
                                    Delete my account
                                </ConfirmButton>
                            </>
                        )}
                    </Form>
                </section>
            </div>
        </AppLayout>
    );
}
