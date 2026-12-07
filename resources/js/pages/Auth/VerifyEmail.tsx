import { Form } from '@inertiajs/react';

import AuthLayout from '../../layouts/AuthLayout';
import { buttonClass } from '../../components/form';

interface Props {
    email: string;
}

export default function VerifyEmail({ email }: Props) {
    return (
        <AuthLayout title="Verify your email" subtitle={`We sent a verification link to ${email}.`}>
            <p className="text-sm text-zinc-400">
                Open the link in the email to confirm your address. The link expires in 60 minutes.
            </p>
            <Form action="/email/verification-notification" method="post" className="mt-4">
                {({ processing }) => (
                    <button type="submit" disabled={processing} className={buttonClass}>
                        Resend the link
                    </button>
                )}
            </Form>
        </AuthLayout>
    );
}
