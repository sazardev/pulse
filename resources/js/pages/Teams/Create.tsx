import { Form, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

export default function Create() {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <Link href="/teams" className="text-sm text-zinc-500 transition hover:text-zinc-300">
                    ← Back to teams
                </Link>
                <h1 className="mt-4 text-2xl font-semibold tracking-tight text-white">Create a team</h1>
                <p className="mt-1 text-sm text-zinc-400">You will be its owner and can invite people afterwards.</p>

                <Form action="/teams" method="post" className="mt-8 space-y-5">
                    {({ processing, errors }) => (
                        <>
                            <Field label="Team name" error={errors.name}>
                                <input name="name" placeholder="Rocket Lab" className={inputClass} />
                            </Field>
                            <button type="submit" disabled={processing} className={`${buttonClass} w-auto px-4`}>
                                Create team
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
