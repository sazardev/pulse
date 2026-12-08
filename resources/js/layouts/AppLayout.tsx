import { Link, usePage } from '@inertiajs/react';
import {
    Bell,
    ChevronDown,
    Columns3,
    History,
    KeyRound,
    ListTodo,
    LogOut,
    MessagesSquare,
    ShieldCheck,
    Siren,
    User,
    Users,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import type { PropsWithChildren } from 'react';
import { useEcho } from '@laravel/echo-react';

import ThemeToggle from '../components/ThemeToggle';
import { Avatar } from '../components/ui';
import type { SharedProps } from '../types';

export default function AppLayout({ children }: PropsWithChildren) {
    const { auth, currentTeam, myTeams = [], unreadNotifications = 0, status } = usePage<SharedProps>().props;

    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-200">
            <div className="mx-auto flex max-w-7xl">
                <aside className="sticky top-0 hidden h-screen min-h-screen w-60 shrink-0 flex-col overflow-y-auto border-r border-zinc-800/80 p-4 md:flex">
                    <div className="flex items-center justify-between">
                        <Link
                            href="/app"
                            className="flex items-center gap-2 px-2 py-1 font-semibold tracking-tight text-white"
                        >
                            <span className="flex size-6 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                                <Siren className="size-3.5" />
                            </span>
                            Pulse
                        </Link>
                        <ThemeToggle />
                    </div>

                    <TeamSwitcher currentTeam={currentTeam} myTeams={myTeams} />

                    <nav className="mt-4 flex flex-1 flex-col gap-1 text-sm">
                        <NavLink href="/app" icon={Siren}>
                            Incidents
                        </NavLink>
                        <NavLink href="/board" icon={Columns3}>
                            Board
                        </NavLink>
                        <NavLink href="/backlog" icon={ListTodo}>
                            Backlog
                        </NavLink>
                        <NavLink href="/activity" icon={History}>
                            Activity
                        </NavLink>
                        <NavLink href="/chat" icon={MessagesSquare}>
                            Chat
                        </NavLink>
                        <NavLink href="/team" icon={Users}>
                            Team
                        </NavLink>
                        <NotificationLink initial={unreadNotifications} userId={auth?.user?.id} />

                        <div className="mt-6 px-2 text-[11px] font-semibold uppercase tracking-wider text-zinc-600">
                            Settings
                        </div>
                        <NavLink href="/settings/profile" icon={User}>
                            Profile
                        </NavLink>
                        <NavLink href="/settings/security" icon={ShieldCheck}>
                            Security
                        </NavLink>
                        <NavLink href="/settings/tokens" icon={KeyRound}>
                            API tokens
                        </NavLink>
                    </nav>

                    {auth?.user && (
                        <div className="mt-4 flex items-center gap-2 border-t border-zinc-800/80 px-2 pt-4 text-sm">
                            <Avatar name={auth.user.name} path={auth.user.avatar_path} />
                            <div className="min-w-0 flex-1">
                                <div className="truncate text-zinc-200">{auth.user.name}</div>
                                <div className="truncate text-xs text-zinc-500">{auth.user.email}</div>
                            </div>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                title="Log out"
                                className="text-zinc-500 transition hover:text-zinc-200"
                            >
                                <LogOut className="size-4" />
                            </Link>
                        </div>
                    )}
                </aside>

                <div className="min-w-0 flex-1">
                    <header className="sticky top-0 z-10 flex items-center justify-between gap-4 border-b border-zinc-800/80 bg-zinc-950/80 px-4 py-3 backdrop-blur md:hidden">
                        <Link href="/app" className="flex items-center gap-2 font-semibold text-white">
                            <span className="flex size-6 items-center justify-center rounded-md bg-red-500/15 text-red-400 ring-1 ring-red-500/30">
                                <Siren className="size-3.5" />
                            </span>
                            Pulse
                        </Link>
                        <nav className="flex items-center gap-3 text-sm text-zinc-400">
                            <Link href="/app">Incidents</Link>
                            <Link href="/chat">Chat</Link>
                            <Link href="/team">Team</Link>
                            <ThemeToggle />
                        </nav>
                    </header>

                    <main className="p-4 sm:p-6 lg:p-10">
                        {typeof status === 'string' && status !== '' && (
                            <div className="mb-6 rounded-lg border border-emerald-500/30 bg-emerald-500/10 px-4 py-3 text-sm text-emerald-300">
                                {status}
                            </div>
                        )}
                        {children}
                    </main>
                </div>
            </div>
        </div>
    );
}

function NotificationLink({ initial, userId }: { initial: number; userId?: number }) {
    const [unread, setUnread] = useState(initial);
    const [toast, setToast] = useState<string | null>(null);

    useEffect(() => setUnread(initial), [initial]);

    useEcho<{ message: string }>(
        userId ? `users.${userId}` : 'users.guest',
        'NotificationCreated',
        (payload) => {
            setUnread((count) => count + 1);
            setToast(payload.message);
        },
        [userId],
    );

    useEffect(() => {
        if (!toast) return;
        const timer = setTimeout(() => setToast(null), 6000);

        return () => clearTimeout(timer);
    }, [toast]);

    return (
        <div className="relative">
            <NavLink href="/notifications" icon={Bell} badge={unread > 0 ? unread : undefined}>
                Notifications
            </NavLink>
            {toast && (
                <button
                    type="button"
                    onClick={() => setToast(null)}
                    className="absolute left-full top-0 z-20 ml-2 w-64 rounded-lg border border-zinc-700 bg-zinc-900 px-3 py-2 text-left text-xs text-zinc-300 shadow-lg"
                >
                    <span className="block font-medium text-zinc-100">New notification</span>
                    {toast}
                </button>
            )}
        </div>
    );
}

function TeamSwitcher({
    currentTeam,
    myTeams,
}: {
    currentTeam?: { id: number; name: string };
    myTeams: Array<{ id: number; team?: { id: number; name: string } }>;
}) {
    if (!currentTeam) return null;

    if (myTeams.length <= 1) {
        return (
            <div className="mt-4 rounded-lg border border-zinc-800 bg-zinc-900/60 px-3 py-2 text-sm text-zinc-300">
                {currentTeam.name}
            </div>
        );
    }

    return (
        <details className="group mt-4">
            <summary className="flex cursor-pointer list-none items-center justify-between rounded-lg border border-zinc-800 bg-zinc-900/60 px-3 py-2 text-sm text-zinc-300 transition hover:border-zinc-700">
                <span className="truncate">{currentTeam.name}</span>
                <ChevronDown className="size-3.5 text-zinc-500 transition group-open:rotate-180" />
            </summary>
            <ul className="mt-1 overflow-hidden rounded-lg border border-zinc-800">
                {myTeams.map((membership) =>
                    membership.team ? (
                        <li key={membership.id}>
                            <Link
                                href={`/teams/${membership.team.id}/switch`}
                                method="post"
                                as="button"
                                className={`block w-full px-3 py-2 text-left text-sm transition hover:bg-zinc-800 ${membership.team.id === currentTeam.id ? 'text-white' : 'text-zinc-400'}`}
                            >
                                {membership.team.name}
                            </Link>
                        </li>
                    ) : null,
                )}
                <li>
                    <Link
                        href="/teams"
                        className="block border-t border-zinc-800 px-3 py-2 text-left text-xs text-zinc-500 transition hover:bg-zinc-800"
                    >
                        Manage teams…
                    </Link>
                </li>
            </ul>
        </details>
    );
}

function NavLink({
    href,
    icon: Icon,
    badge,
    children,
}: {
    href: string;
    icon: React.ComponentType<{ className?: string }>;
    badge?: number;
    children: React.ReactNode;
}) {
    const { url } = usePage();
    const active = url === href || (href !== '/app' && url.startsWith(href));

    return (
        <Link
            href={href}
            className={`flex items-center justify-between rounded-lg px-2 py-1.5 transition ${
                active ? 'bg-zinc-900 text-white' : 'text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100'
            }`}
        >
            <span className="flex items-center gap-2">
                <Icon className="size-4" />
                {children}
            </span>
            {badge !== undefined && (
                <span className="rounded-full bg-red-500/15 px-1.5 text-[11px] text-red-400 ring-1 ring-red-500/30">
                    {badge}
                </span>
            )}
        </Link>
    );
}
