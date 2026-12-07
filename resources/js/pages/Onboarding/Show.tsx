import { Form, Link } from '@inertiajs/react';
import { ArrowRight, Check, Siren } from 'lucide-react';

import ThemeToggle from '../../components/ThemeToggle';
import { buttonClass, Field, inputClass } from '../../components/form';

interface Props {
    hasTeam: boolean;
    hasIncident: boolean;
    hasUsername: boolean;
    hasAvatar: boolean;
    onboarded: boolean;
}

export default function Show({ hasTeam, hasIncident, hasUsername, hasAvatar, onboarded }: Props) {
    return (
        <div className="min-h-screen bg-zinc-950 px-4 text-zinc-200">
            <header className="mx-auto flex max-w-2xl items-center justify-between py-4">
                <div className="flex items-center gap-2 font-semibold tracking-tight text-white">
                    <span className="flex size-7 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                        ●
                    </span>
                    Pulse
                </div>
                <ThemeToggle />
            </header>

            <main className="mx-auto max-w-2xl pb-20 pt-8">
                <h1 className="text-3xl font-semibold tracking-tight text-white">Welcome to Pulse</h1>
                <p className="mt-2 text-zinc-400">Three quick steps and you're ready to handle incidents like a pro.</p>

                {onboarded && (
                    <div className="mt-6 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-300">
                        You're already onboarded. Feel free to revisit these steps.
                    </div>
                )}

                <ol className="mt-8 space-y-4">
                    <Step number={1} title="Set up your profile" done={hasUsername}>
                        <p className="text-sm text-zinc-400">
                            Pick a username (so teammates can @mention you) and, if you want, a photo.
                        </p>
                        <div className="mt-2 flex items-center gap-2 text-xs text-zinc-500">
                            <span>{hasUsername ? 'Username set' : 'No username yet'}</span>
                            <span>·</span>
                            <span>{hasAvatar ? 'Photo uploaded' : 'No photo yet'}</span>
                        </div>
                        <Link
                            href="/settings/profile"
                            className="mt-3 inline-block rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800"
                        >
                            Edit profile
                        </Link>
                    </Step>

                    <Step number={2} title="Create or join a team" done={hasTeam}>
                        {hasTeam ? (
                            <p className="text-sm text-zinc-400">
                                You're in a team already. You can invite people from the Team page.
                            </p>
                        ) : (
                            <Form action="/teams" method="post" className="mt-3 space-y-3">
                                {({ processing, errors }) => (
                                    <>
                                        <Field label="Team name" error={errors.name}>
                                            <input name="name" placeholder="Rocket Lab" className={inputClass} />
                                        </Field>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className={`${buttonClass} w-auto px-4`}
                                        >
                                            Create team
                                        </button>
                                    </>
                                )}
                            </Form>
                        )}
                    </Step>

                    <Step number={3} title="Report your first incident" done={hasIncident}>
                        <p className="text-sm text-zinc-400">
                            Describe an outage, a bug or anything the team should act on.
                        </p>
                        {hasTeam ? (
                            <Link
                                href="/incidents/create"
                                className="mt-3 inline-block rounded-lg border border-zinc-700 px-3 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800"
                            >
                                Report incident
                            </Link>
                        ) : (
                            <p className="mt-2 text-xs text-zinc-600">Create a team first.</p>
                        )}
                    </Step>
                </ol>

                <Form action="/onboarding" method="post" className="mt-8">
                    {({ processing }) => (
                        <button
                            type="submit"
                            disabled={processing || !hasTeam}
                            className={`${buttonClass} w-auto px-5`}
                        >
                            Go to the dashboard
                            <ArrowRight className="size-4" />
                        </button>
                    )}
                </Form>
            </main>
        </div>
    );
}

function Step({
    number,
    title,
    done,
    children,
}: {
    number: number;
    title: string;
    done: boolean;
    children: React.ReactNode;
}) {
    return (
        <li className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-5">
            <div className="flex items-center gap-3">
                <span
                    className={`flex size-7 items-center justify-center rounded-full text-sm font-semibold ring-1 ring-inset ${
                        done
                            ? 'bg-emerald-500/15 text-emerald-400 ring-emerald-500/30'
                            : 'bg-zinc-800 text-zinc-400 ring-zinc-700'
                    }`}
                >
                    {done ? <Check className="size-4" /> : number}
                </span>
                <h2 className={`font-medium ${done ? 'text-zinc-400 line-through' : 'text-zinc-100'}`}>{title}</h2>
            </div>
            <div className="mt-3 pl-10">{children}</div>
        </li>
    );
}
