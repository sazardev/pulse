import { Form } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    token: string;
    email: string | null;
}

export default function ResetPassword({ token, email }: Props) {
    return (
        <AuthLayout title="Set a new password">
            <Form action="/reset-password" method="post" className="space-y-4">
                {({ processing, errors }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field label="Email" error={errors.email}>
                            <input
                                type="email"
                                name="email"
                                defaultValue={email ?? ''}
                                readOnly
                                autoComplete="username"
                                className={inputClass}
                            />
                        </Field>
                        <Field label="New password" error={errors.password}>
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
                            Reset password
                        </button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
