import { Form, Link } from '@inertiajs/react';

import SocialButtons from '../../components/social';
import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

export default function Login() {
    return (
        <AuthLayout title="Welcome back" subtitle="Log in to keep an eye on your incidents.">
            <Form action="/login" method="post" className="space-y-4">
                {({ processing, errors }) => (
                    <>
                        <Field label="Email" error={errors.email}>
                            <input type="email" name="email" autoComplete="email" className={inputClass} />
                        </Field>
                        <Field label="Password" error={errors.password}>
                            <input
                                type="password"
                                name="password"
                                autoComplete="current-password"
                                className={inputClass}
                            />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-zinc-400">
                            <input
                                type="checkbox"
                                name="remember"
                                value="1"
                                className="rounded border-zinc-700 bg-zinc-900"
                            />
                            Remember me
                        </label>
                        <button type="submit" disabled={processing} className={buttonClass}>
                            Log in
                        </button>
                    </>
                )}
            </Form>
            <div className="mt-4 flex items-center justify-between text-sm text-zinc-500">
                <Link href="/forgot-password" className="hover:text-zinc-300">
                    Forgot password?
                </Link>
                <Link href="/register" className="text-zinc-300 underline underline-offset-4 hover:text-white">
                    Create account
                </Link>
            </div>
            <SocialButtons />
        </AuthLayout>
    );
}
