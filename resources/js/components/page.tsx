import { ArrowLeft, Inbox } from 'lucide-react';
import type { PropsWithChildren, ReactNode } from 'react';

import { Link } from '@inertiajs/react';

export function BackLink({ href, children }: PropsWithChildren<{ href: string }>) {
    return (
        <Link
            href={href}
            className="inline-flex items-center gap-1.5 text-sm text-zinc-500 transition hover:text-zinc-300"
        >
            <ArrowLeft className="size-3.5" />
            {children}
        </Link>
    );
}

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: string;
    actions?: ReactNode;
}) {
    return (
        <div className="flex flex-wrap items-end justify-between gap-4">
            <div>
                <h1 className="text-2xl font-semibold tracking-tight text-white">{title}</h1>
                {description && <p className="mt-1 text-sm text-zinc-400">{description}</p>}
            </div>
            {actions}
        </div>
    );
}

export function EmptyState({
    title,
    description,
    action,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-zinc-800 px-6 py-12 text-center">
            <Inbox className="size-6 text-zinc-600" />
            <p className="text-sm font-medium text-zinc-300">{title}</p>
            {description && <p className="max-w-sm text-xs text-zinc-500">{description}</p>}
            {action && <div className="mt-2">{action}</div>}
        </div>
    );
}

export function SectionTitle({ children }: PropsWithChildren) {
    return <h2 className="text-sm font-semibold uppercase tracking-wide text-zinc-500">{children}</h2>;
}
