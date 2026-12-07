const severityStyles: Record<string, string> = {
    critical: 'bg-red-500/15 text-red-400 ring-red-500/30',
    high: 'bg-orange-500/15 text-orange-400 ring-orange-500/30',
    medium: 'bg-yellow-500/15 text-yellow-400 ring-yellow-500/30',
    low: 'bg-sky-500/15 text-sky-400 ring-sky-500/30',
};

const statusStyles: Record<string, string> = {
    open: 'bg-red-500/15 text-red-400 ring-red-500/30',
    acknowledged: 'bg-amber-500/15 text-amber-400 ring-amber-500/30',
    investigating: 'bg-violet-500/15 text-violet-400 ring-violet-500/30',
    resolved: 'bg-emerald-500/15 text-emerald-400 ring-emerald-500/30',
    closed: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
};

const roleStyles: Record<string, string> = {
    owner: 'bg-red-500/15 text-red-400 ring-red-500/30',
    admin: 'bg-amber-500/15 text-amber-400 ring-amber-500/30',
    member: 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30',
};

export function SeverityBadge({ severity }: { severity: string }) {
    return (
        <span
            className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ring-1 ring-inset ${severityStyles[severity] ?? 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30'}`}
        >
            {severity}
        </span>
    );
}

export function StatusBadge({ status }: { status: string }) {
    return (
        <span
            className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium capitalize ring-1 ring-inset ${statusStyles[status] ?? 'bg-zinc-500/15 text-zinc-400 ring-zinc-500/30'}`}
        >
            {status}
        </span>
    );
}

export function RoleBadge({ role }: { role: string }) {
    return (
        <span
            className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium capitalize ring-1 ring-inset ${roleStyles[role] ?? roleStyles.member}`}
        >
            {role}
        </span>
    );
}

export function Avatar({ name, path, size = 'size-7' }: { name: string; path?: string | null; size?: string }) {
    if (path) {
        return (
            <img
                src={`/storage/${path}`}
                alt={name}
                className={`${size} shrink-0 rounded-full object-cover ring-1 ring-zinc-700`}
            />
        );
    }

    const initials = name
        .split(' ')
        .map((part) => part[0])
        .slice(0, 2)
        .join('')
        .toUpperCase();

    return (
        <span
            className={`flex ${size} shrink-0 items-center justify-center rounded-full bg-zinc-700 text-[11px] font-semibold text-zinc-200`}
        >
            {initials}
        </span>
    );
}

export function formatDate(value: string | null): string {
    if (!value) return '—';

    return new Date(value).toLocaleString(undefined, {
        dateStyle: 'medium',
        timeStyle: 'short',
    });
}

export function formatDay(value: string | null): string {
    if (!value) return '—';

    return new Date(value).toLocaleDateString(undefined, { dateStyle: 'medium' });
}
