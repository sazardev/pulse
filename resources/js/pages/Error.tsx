import { Link } from '@inertiajs/react';
import { AlertTriangle, ArrowLeft, Ban, FileQuestion, ServerCrash } from 'lucide-react';

import ThemeToggle from '../components/ThemeToggle';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const Icon =
        error.status === 404
            ? FileQuestion
            : error.status === 403
              ? Ban
              : error.status >= 500
                ? ServerCrash
                : AlertTriangle;

    return (
        <div className="flex min-h-screen flex-col bg-zinc-950 px-4 text-zinc-200">
            <header className="flex items-center justify-between py-4">
                <Link href="/" className="flex items-center gap-2 text-lg font-semibold tracking-tight text-white">
                    <span className="flex size-7 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                        ●
                    </span>
                    Pulse
                </Link>
                <ThemeToggle />
            </header>

            <main className="flex flex-1 items-center justify-center pb-20">
                <div className="w-full max-w-md rounded-xl border border-zinc-800 bg-zinc-900/40 p-8 text-center">
                    <Icon className="mx-auto size-8 text-zinc-500" />
                    <div className="mt-4 text-5xl font-semibold tracking-tight text-white">{error.status}</div>
                    <p className="mt-2 text-sm text-zinc-400">{error.message || 'Something went wrong.'}</p>
                    <div className="mt-6 flex justify-center gap-2">
                        <Link
                            href="/"
                            className="inline-flex items-center gap-2 rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white transition hover:bg-red-400"
                        >
                            <ArrowLeft className="size-4" />
                            Back home
                        </Link>
                    </div>
                </div>
            </main>
        </div>
    );
}
