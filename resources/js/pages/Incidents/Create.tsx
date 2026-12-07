import { Form, Link } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import AppLayout from '../../layouts/AppLayout';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    severities: string[];
    categories: string[];
    aiTriage: boolean;
}

const signals: Array<[RegExp, string]> = [
    [/(outage|down|500|data loss|breach|security|payment|checkout)/i, 'critical'],
    [/(slow|timeout|latency|error|fail|crash)/i, 'high'],
    [/(stale|delay|warning|degraded)/i, 'medium'],
];

function suggestSeverity(title: string): string | null {
    for (const [pattern, severity] of signals) {
        if (pattern.test(title)) return severity;
    }

    return null;
}

export default function Create({ severities, categories, aiTriage }: Props) {
    const [title, setTitle] = useState('');
    const [severity, setSeverity] = useState(severities[0] ?? 'medium');
    const suggestion = useMemo(() => (aiTriage ? suggestSeverity(title) : null), [title, aiTriage]);

    return (
        <AppLayout>
            <div className="mx-auto max-w-2xl">
                <Link href="/app" className="text-sm text-zinc-500 transition hover:text-zinc-300">
                    ← Back to incidents
                </Link>
                <h1 className="mt-4 text-2xl font-semibold tracking-tight text-white">Report an incident</h1>
                <p className="mt-1 text-sm text-zinc-400">Describe what's happening and how bad it is.</p>

                <Form action="/incidents" method="post" className="mt-8 space-y-5">
                    {({ processing, errors }) => (
                        <>
                            <Field label="Title" error={errors.title}>
                                <input
                                    name="title"
                                    value={title}
                                    onChange={(event) => setTitle(event.target.value)}
                                    placeholder="Checkout API returning 500s"
                                    className={inputClass}
                                />
                            </Field>
                            <Field label="Description" error={errors.description}>
                                <textarea
                                    name="description"
                                    rows={6}
                                    placeholder="What triggered it, who is affected, what have you tried…"
                                    className={`${inputClass} resize-y`}
                                />
                            </Field>
                            <Field label="Category" error={errors.category}>
                                <select name="category" defaultValue="general" className={inputClass}>
                                    {categories.map((category) => (
                                        <option key={category} value={category}>
                                            {category}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            <Field label="Severity" error={errors.severity}>
                                <select
                                    name="severity"
                                    value={severity}
                                    onChange={(event) => setSeverity(event.target.value)}
                                    className={inputClass}
                                >
                                    {severities.map((value) => (
                                        <option key={value} value={value}>
                                            {value}
                                        </option>
                                    ))}
                                </select>
                            </Field>

                            {aiTriage && (
                                <div className="rounded-lg border border-violet-500/30 bg-violet-500/10 px-3 py-2 text-sm text-violet-300">
                                    AI triage is on.{' '}
                                    {suggestion ? (
                                        <>
                                            It suggests <strong className="capitalize">{suggestion}</strong> based on
                                            the title.{' '}
                                            <button
                                                type="button"
                                                onClick={() => setSeverity(suggestion)}
                                                className="underline underline-offset-4 hover:text-violet-200"
                                            >
                                                Use it
                                            </button>
                                        </>
                                    ) : (
                                        'Start typing a title and it will suggest a severity.'
                                    )}
                                </div>
                            )}

                            <button type="submit" disabled={processing} className={`${buttonClass} w-auto px-4`}>
                                Report incident
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
