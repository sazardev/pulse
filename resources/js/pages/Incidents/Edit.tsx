import { Form, Link } from '@inertiajs/react';

import { BackLink } from '../../components/page';
import AppLayout from '../../layouts/AppLayout';
import type { Incident } from '../../types';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    incident: Incident;
    severities: string[];
    categories: string[];
}

export default function Edit({ incident, severities, categories }: Props) {
    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <BackLink href="/app">Back to incident</BackLink>
                <Link
                    href={`/incidents/${incident.id}`}
                    className="text-sm text-zinc-500 transition hover:text-zinc-300"
                >
                    ← Back to incident
                </Link>
                <h1 className="mt-4 text-2xl font-semibold tracking-tight text-white">Edit incident</h1>

                <Form action={`/incidents/${incident.id}`} method="put" className="mt-8 space-y-5">
                    {({ processing, errors }) => (
                        <>
                            <Field label="Title" error={errors.title}>
                                <input name="title" defaultValue={incident.title} className={inputClass} />
                            </Field>
                            <Field label="Description" error={errors.description}>
                                <textarea
                                    name="description"
                                    rows={6}
                                    defaultValue={incident.description}
                                    className={`${inputClass} resize-y`}
                                />
                            </Field>
                            <Field label="Category" error={errors.category}>
                                <select name="category" defaultValue={incident.category} className={inputClass}>
                                    {categories.map((category) => (
                                        <option key={category} value={category}>
                                            {category}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            <Field label="Severity" error={errors.severity}>
                                <select name="severity" defaultValue={incident.severity} className={inputClass}>
                                    {severities.map((severity) => (
                                        <option key={severity} value={severity}>
                                            {severity}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            <button type="submit" disabled={processing} className={`${buttonClass} w-auto px-4`}>
                                Save changes
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
