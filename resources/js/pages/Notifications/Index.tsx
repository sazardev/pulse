import { Form, Link } from '@inertiajs/react';

import { formatDate } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { UserNotification } from '../../types';

interface Props {
    notifications: UserNotification[];
}

export default function Index({ notifications }: Props) {
    const unread = notifications.filter((notification) => notification.read_at === null).length;

    return (
        <AppLayout>
            <div className="mx-auto max-w-3xl">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight text-white">Notifications</h1>
                        <p className="mt-1 text-sm text-zinc-400">
                            {unread} unread of the latest {notifications.length}.
                        </p>
                    </div>
                    {unread > 0 && (
                        <Form action="/notifications" method="put">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="text-sm text-zinc-400 transition hover:text-zinc-200"
                                >
                                    Mark all as read
                                </button>
                            )}
                        </Form>
                    )}
                </div>

                <ul className="mt-6 divide-y divide-zinc-800 overflow-hidden rounded-xl border border-zinc-800">
                    {notifications.length === 0 && (
                        <li className="px-4 py-10 text-center text-sm text-zinc-500">Nothing here yet.</li>
                    )}
                    {notifications.map((notification) => (
                        <li
                            key={notification.id}
                            className={`flex items-center gap-3 px-4 py-3 ${notification.read_at ? 'bg-zinc-900/20' : 'bg-zinc-900/60'}`}
                        >
                            <span
                                className={`size-2 shrink-0 rounded-full ${notification.read_at ? 'bg-zinc-700' : 'bg-red-500'}`}
                            />
                            <div className="min-w-0 flex-1">
                                {notification.url ? (
                                    <Link
                                        href={notification.url}
                                        className="block truncate text-sm text-zinc-200 hover:text-white"
                                    >
                                        {notification.message}
                                    </Link>
                                ) : (
                                    <span className="block truncate text-sm text-zinc-200">{notification.message}</span>
                                )}
                                <div className="text-xs text-zinc-500">{formatDate(notification.created_at)}</div>
                            </div>
                            {!notification.read_at && (
                                <Form action={`/notifications/${notification.id}`} method="put">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="text-xs text-zinc-500 hover:text-zinc-300"
                                        >
                                            Mark read
                                        </button>
                                    )}
                                </Form>
                            )}
                        </li>
                    ))}
                </ul>
            </div>
        </AppLayout>
    );
}
