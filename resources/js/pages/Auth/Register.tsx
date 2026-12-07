import { Form, Link } from '@inertiajs/react';

import SocialButtons from '../../components/social';
import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

export default function Register() {
    return (
        <AuthLayout title="Create your account" subtitle="Start tracking incidents in seconds.">
            <Form action="/register" method="post" className="space-y-4">
                {({ processing, errors }) => (
                    <>
                        <Field label="Name" error={errors.name}>
                            <input name="name" autoComplete="name" className={inputClass} />
                        </Field>
                        <Field label="Email" error={errors.email}>
                            <input type="email" name="email" autoComplete="email" className={inputClass} />
                        </Field>
                        <Field label="Password" error={errors.password}>
                            <input type="password" name="password" autoComplete="new-password" className={inputClass} />
                        </Field>
                        <Field label="Confirm password">
                            <input
                                type="password"
                                name="password_confirmation"
                                autoComplete="new-password"
                                className={inputClass}
                            />
                        </Field>
                        <button type="submit" disabled={processing} className={buttonClass}>
                            Create account
                        </button>
                    </>
                )}
            </Form>
            <p className="mt-4 text-sm text-zinc-500">
                Already registered?{' '}
                <Link href="/login" className="text-zinc-300 underline underline-offset-4 hover:text-white">
                    Log in
                </Link>
            </p>
            <SocialButtons />
        </AuthLayout>
    );
}
