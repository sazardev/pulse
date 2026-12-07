import { Siren } from 'lucide-react';
import type { PropsWithChildren } from 'react';

import ThemeToggle from '../components/ThemeToggle';

export default function AuthLayout({
    title,
    subtitle,
    children,
}: PropsWithChildren<{ title: string; subtitle?: string }>) {
    return (
        <div className="flex min-h-screen flex-col bg-zinc-950 px-4 text-zinc-200">
            <header className="flex items-center justify-between py-4">
                <div className="flex items-center gap-2 text-lg font-semibold tracking-tight text-white">
                    <span className="flex size-7 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                        <Siren className="size-4" />
                    </span>
                    Pulse
                </div>
                <ThemeToggle />
            </header>
            <div className="flex flex-1 items-center justify-center pb-20">
                <div className="w-full max-w-sm">
                    <div className="rounded-xl border border-zinc-800 bg-zinc-900/40 p-6">
                        <h1 className="text-xl font-semibold tracking-tight text-white">{title}</h1>
                        {subtitle && <p className="mt-1 text-sm text-zinc-400">{subtitle}</p>}
                        <div className="mt-6">{children}</div>
                    </div>
                </div>
            </div>
        </div>
    );
}
