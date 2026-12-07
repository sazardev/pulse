import { Form, Link } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

export default function ForgotPassword() {
    return (
        <AuthLayout title="Forgot your password?" subtitle="We'll email you a link to set a new one.">
            <Form action="/forgot-password" method="post" className="space-y-4">
                {({ processing, errors }) => (
                    <>
                        <Field label="Email" error={errors.email}>
                            <input type="email" name="email" autoComplete="email" className={inputClass} />
                        </Field>
                        <button type="submit" disabled={processing} className={buttonClass}>
                            Email me a reset link
                        </button>
                    </>
                )}
            </Form>
            <p className="mt-4 text-sm text-zinc-500">
                <Link href="/login" className="text-zinc-300 underline underline-offset-4 hover:text-white">
                    Back to login
                </Link>
            </p>
        </AuthLayout>
    );
}
