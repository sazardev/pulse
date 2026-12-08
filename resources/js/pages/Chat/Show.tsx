import { Link, router, useForm } from '@inertiajs/react';
import {
    CornerUpLeft,
    Eye,
    Hash,
    Heart,
    Laugh,
    Mail,
    Megaphone,
    PartyPopper,
    Plus,
    Send,
    ThumbsUp,
    Trash2,
    X,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';

import { Avatar, formatDate, formatDay } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Conversation, Message, MessageReaction, TeamMember } from '../../types';

interface Props {
    conversation: Conversation;
    messages: Message[];
    conversations: Conversation[];
    unreadCounts: Record<string, number>;
    members: TeamMember[];
    canAnnounce: boolean;
    reactions: string[];
    currentUserId: number;
}

const REACTIONS: Record<string, { icon: LucideIcon; label: string }> = {
    like: { icon: ThumbsUp, label: 'Like' },
    love: { icon: Heart, label: 'Love' },
    celebrate: { icon: PartyPopper, label: 'Celebrate' },
    laugh: { icon: Laugh, label: 'Laugh' },
    eyes: { icon: Eye, label: 'Eyes' },
};

function conversationTitle(conversation: Conversation, currentUserId: number, members: TeamMember[]): string {
    if (conversation.type === 'general') return 'General';
    if (conversation.name) return conversation.name;

    const otherID = conversation.members?.find((member) => member.user_id !== currentUserId)?.user_id;
    const other = members.find((member) => member.user_id === otherID)?.user;

    return other?.name ?? 'Private chat';
}

function summarizeReactions(reactions: MessageReaction[] = [], currentUserId: number) {
    const summary = new Map<string, { count: number; mine: boolean }>();
    for (const reaction of reactions) {
        const entry = summary.get(reaction.emoji) ?? { count: 0, mine: false };
        entry.count += 1;
        entry.mine = entry.mine || reaction.user_id === currentUserId;
        summary.set(reaction.emoji, entry);
    }

    return [...summary.entries()];
}

function sameGroup(previous: Message | undefined, message: Message): boolean {
    if (
        !previous ||
        previous.user_id !== message.user_id ||
        previous.kind === 'announcement' ||
        message.kind === 'announcement'
    ) {
        return false;
    }

    const gap = new Date(message.created_at).getTime() - new Date(previous.created_at).getTime();

    return gap < 5 * 60 * 1000 && formatDay(previous.created_at) === formatDay(message.created_at);
}

export default function Show({
    conversation,
    messages,
    conversations,
    unreadCounts,
    members,
    canAnnounce,
    reactions,
    currentUserId,
}: Props) {
    const [replyTo, setReplyTo] = useState<Message | null>(null);
    const [announcing, setAnnouncing] = useState(false);
    const scrollRef = useRef<HTMLDivElement>(null);
    const atBottom = useRef(true);

    useEffect(() => {
        const element = scrollRef.current;
        if (element && atBottom.current) {
            element.scrollTop = element.scrollHeight;
        }
    }, [messages.length]);

    const mentionables = useMemo(
        () =>
            members
                .map((member) => member.user)
                .filter((user): user is NonNullable<TeamMember['user']> => Boolean(user?.username)),
        [members],
    );

    return (
        <AppLayout>
            <div className="flex h-[calc(100dvh-7rem)] min-h-[420px] flex-col overflow-hidden rounded-xl border border-zinc-800 bg-zinc-900/40 lg:flex-row">
                <aside
                    className="hidden w-60 shrink-0 flex-col border-r border-zinc-800 lg:flex"
                    aria-label="Conversations"
                >
                    <div className="px-3 py-2 text-[11px] font-semibold uppercase tracking-wider text-zinc-600">
                        Conversations
                    </div>
                    <ConversationList
                        conversations={conversations}
                        unreadCounts={unreadCounts}
                        activeID={conversation.id}
                        currentUserId={currentUserId}
                        members={members}
                    />
                    <div className="mt-auto border-t border-zinc-800 p-3">
                        <NewChatForm members={members} currentUserId={currentUserId} />
                    </div>
                </aside>

                <div className="flex min-h-0 flex-1 flex-col">
                    <header className="flex items-center justify-between gap-3 border-b border-zinc-800 px-4 py-3">
                        <div className="min-w-0">
                            <h1 className="truncate font-medium text-zinc-100">
                                {conversationTitle(conversation, currentUserId, members)}
                            </h1>
                            <p className="text-xs text-zinc-500">
                                {conversation.type === 'general' ? 'Everyone in the team' : 'Private conversation'}
                            </p>
                        </div>
                        <div className="flex items-center gap-2">
                            <div className="flex -space-x-2" aria-hidden>
                                {members.slice(0, 4).map((member) => (
                                    <Avatar
                                        key={member.id}
                                        name={member.user?.name ?? '?'}
                                        path={member.user?.avatar_path}
                                    />
                                ))}
                            </div>
                            <Link
                                href="/team"
                                className="hidden rounded-lg border border-zinc-800 px-2 py-1 text-xs text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-200 sm:block"
                            >
                                Members
                            </Link>
                        </div>
                    </header>

                    <div className="space-y-2 border-b border-zinc-800 p-2 lg:hidden">
                        <div className="flex gap-2 overflow-x-auto pb-1" role="list" aria-label="Conversations">
                            {conversations.map((item) => (
                                <Link
                                    key={item.id}
                                    href={`/chat/${item.id}`}
                                    role="listitem"
                                    className={`flex shrink-0 items-center gap-1.5 rounded-full border px-3 py-1 text-xs transition ${
                                        item.id === conversation.id
                                            ? 'border-red-500/40 bg-red-500/10 text-red-300'
                                            : 'border-zinc-800 text-zinc-400'
                                    }`}
                                >
                                    {item.type === 'general' ? (
                                        <Hash className="size-3" />
                                    ) : (
                                        <Mail className="size-3" />
                                    )}
                                    {conversationTitle(item, currentUserId, members)}
                                    {(unreadCounts[String(item.id)] ?? 0) > 0 && (
                                        <span className="size-1.5 rounded-full bg-red-500" aria-label="unread" />
                                    )}
                                </Link>
                            ))}
                        </div>
                        <NewChatForm members={members} currentUserId={currentUserId} />
                    </div>

                    <div
                        ref={scrollRef}
                        onScroll={(event) => {
                            const element = event.currentTarget;
                            atBottom.current = element.scrollHeight - element.scrollTop - element.clientHeight < 80;
                        }}
                        className="flex-1 space-y-1 overflow-y-auto px-3 py-4 sm:px-4"
                        role="log"
                        aria-live="polite"
                        aria-label="Messages"
                    >
                        {messages.length === 0 && (
                            <div className="flex h-full flex-col items-center justify-center gap-2 text-center">
                                <Hash className="size-6 text-zinc-700" />
                                <p className="text-sm text-zinc-500">No messages yet. Start the conversation.</p>
                            </div>
                        )}

                        {messages.map((message, index) => {
                            const previous = messages[index - 1];
                            const newDay =
                                !previous || formatDay(previous.created_at) !== formatDay(message.created_at);
                            const grouped = sameGroup(previous, message);

                            return (
                                <div key={message.id}>
                                    {newDay && (
                                        <div className="my-4 flex items-center gap-3 text-[11px] uppercase tracking-wide text-zinc-600">
                                            <span className="h-px flex-1 bg-zinc-800" />
                                            {formatDay(message.created_at)}
                                            <span className="h-px flex-1 bg-zinc-800" />
                                        </div>
                                    )}
                                    <MessageItem
                                        message={message}
                                        grouped={grouped}
                                        own={message.user_id === currentUserId}
                                        reactions={reactions}
                                        currentUserId={currentUserId}
                                        onReply={setReplyTo}
                                    />
                                </div>
                            );
                        })}
                    </div>

                    <div className="border-t border-zinc-800 p-3">
                        {replyTo && (
                            <div className="mb-2 flex items-center justify-between gap-2 rounded-lg border-l-2 border-red-500/60 bg-zinc-800/60 px-2 py-1 text-xs text-zinc-400">
                                <span className="truncate">
                                    Replying to <span className="text-zinc-200">{replyTo.user?.name}</span>:{' '}
                                    {replyTo.body}
                                </span>
                                <button
                                    type="button"
                                    onClick={() => setReplyTo(null)}
                                    aria-label="Cancel reply"
                                    className="text-zinc-500 transition hover:text-zinc-200"
                                >
                                    <X className="size-3.5" />
                                </button>
                            </div>
                        )}

                        <Composer
                            conversation={conversation}
                            mentionables={mentionables}
                            replyTo={replyTo}
                            announcing={announcing}
                            setAnnouncing={setAnnouncing}
                            canAnnounce={canAnnounce && conversation.type === 'general'}
                            onSent={() => {
                                setReplyTo(null);
                                atBottom.current = true;
                            }}
                        />
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}

function ConversationList({
    conversations,
    unreadCounts,
    activeID,
    currentUserId,
    members,
}: {
    conversations: Conversation[];
    unreadCounts: Record<string, number>;
    activeID: number;
    currentUserId: number;
    members: TeamMember[];
}) {
    return (
        <ul className="space-y-0.5 px-2">
            {conversations.map((item) => {
                const unread = unreadCounts[String(item.id)] ?? 0;
                const active = item.id === activeID;

                return (
                    <li key={item.id}>
                        <Link
                            href={`/chat/${item.id}`}
                            aria-current={active ? 'page' : undefined}
                            className={`flex items-center gap-2 rounded-lg px-2 py-1.5 text-sm transition ${
                                active
                                    ? 'bg-zinc-800 text-white'
                                    : 'text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200'
                            }`}
                        >
                            {item.type === 'general' ? (
                                <Hash className="size-3.5 shrink-0" />
                            ) : (
                                <Mail className="size-3.5 shrink-0" />
                            )}
                            <span className="truncate">{conversationTitle(item, currentUserId, members)}</span>
                            {unread > 0 && (
                                <span
                                    className="ml-auto rounded-full bg-red-500/15 px-1.5 text-[11px] text-red-400 ring-1 ring-red-500/30"
                                    aria-label={`${unread} unread`}
                                >
                                    {unread}
                                </span>
                            )}
                        </Link>
                    </li>
                );
            })}
        </ul>
    );
}

function NewChatForm({ members, currentUserId }: { members: TeamMember[]; currentUserId: number }) {
    const { data, setData, post, processing, errors, reset } = useForm({ member_id: '', name: '' });
    const others = members.filter((member) => member.user_id !== currentUserId);

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/chat', { onSuccess: () => reset() });
    }

    return (
        <details className="group">
            <summary className="flex cursor-pointer list-none items-center gap-2 rounded-lg px-2 py-1.5 text-sm text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-200">
                <Plus className="size-4" />
                New private chat
            </summary>
            <form onSubmit={submit} className="mt-2 space-y-2">
                <label className="block text-xs text-zinc-500" htmlFor="new-chat-member">
                    Chat with
                </label>
                <select
                    id="new-chat-member"
                    value={data.member_id}
                    onChange={(event) => setData('member_id', event.target.value)}
                    className="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-2 py-1.5 text-sm text-zinc-300 focus:border-zinc-600 focus:outline-none"
                >
                    <option value="">Choose a member…</option>
                    {others.map((member) => (
                        <option key={member.id} value={member.user_id}>
                            {member.user?.name}
                        </option>
                    ))}
                </select>
                {errors.member_id && <p className="text-xs text-red-400">{errors.member_id}</p>}
                <input
                    aria-label="Optional label"
                    placeholder="Optional label"
                    value={data.name}
                    onChange={(event) => setData('name', event.target.value)}
                    className="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-2 py-1.5 text-sm text-zinc-300 focus:border-zinc-600 focus:outline-none"
                />
                <button
                    type="submit"
                    disabled={processing}
                    className="w-full rounded-lg border border-zinc-700 px-2 py-1.5 text-sm text-zinc-300 transition hover:bg-zinc-800 disabled:opacity-50"
                >
                    Start chat
                </button>
            </form>
        </details>
    );
}

function MessageItem({
    message,
    grouped,
    own,
    reactions,
    currentUserId,
    onReply,
}: {
    message: Message;
    grouped: boolean;
    own: boolean;
    reactions: string[];
    currentUserId: number;
    onReply: (message: Message) => void;
}) {
    const summary = summarizeReactions(message.reactions, currentUserId);

    function react(key: string) {
        router.post(`/messages/${message.id}/reactions`, { emoji: key }, { preserveScroll: true });
    }

    if (message.kind === 'announcement') {
        return (
            <article className="my-3 rounded-xl border border-amber-500/30 bg-amber-500/10 p-4">
                <div className="flex items-center gap-2 text-xs font-medium uppercase tracking-wide text-amber-400">
                    <Megaphone className="size-3.5" />
                    Announcement · {message.user?.name ?? 'Team'} · {formatDate(message.created_at)}
                </div>
                <p className="mt-2 whitespace-pre-wrap break-words text-sm text-amber-100">{message.body}</p>
                <div className="mt-2 flex flex-wrap items-center gap-1">
                    <ReactionChips summary={summary} onReact={react} />
                    <ReactionPicker reactions={reactions} onReact={react} />
                </div>
            </article>
        );
    }

    return (
        <article className={`group flex gap-2.5 py-0.5 ${own ? 'flex-row-reverse' : ''}`}>
            <div className="w-7 shrink-0">
                {!grouped && <Avatar name={message.user?.name ?? '?'} path={message.user?.avatar_path} />}
            </div>

            <div className={`min-w-0 max-w-[85%] sm:max-w-[70%] ${own ? 'items-end text-right' : ''} flex flex-col`}>
                {!grouped && (
                    <div className={`mb-0.5 flex items-baseline gap-2 text-xs ${own ? 'justify-end' : ''}`}>
                        <span className="font-medium text-zinc-300">
                            {own ? 'You' : (message.user?.name ?? `user #${message.user_id}`)}
                        </span>
                        <time dateTime={message.created_at} className="text-zinc-600">
                            {new Date(message.created_at).toLocaleTimeString(undefined, {
                                hour: '2-digit',
                                minute: '2-digit',
                            })}
                        </time>
                    </div>
                )}

                <div
                    className={`rounded-2xl px-3 py-2 text-sm ring-1 ring-inset ${
                        own
                            ? 'rounded-tr-sm bg-red-500/10 text-zinc-100 ring-red-500/20'
                            : 'rounded-tl-sm bg-zinc-800/60 text-zinc-200 ring-zinc-700/40'
                    }`}
                >
                    {message.parent && (
                        <div className="mb-1 border-l-2 border-zinc-600 pl-2 text-left text-xs text-zinc-400">
                            <span className="text-zinc-300">{message.parent.user?.name}</span>: {message.parent.body}
                        </div>
                    )}
                    <p className="whitespace-pre-wrap break-words text-left">{message.body}</p>
                </div>

                <div className={`mt-1 flex flex-wrap items-center gap-1 ${own ? 'justify-end' : ''}`}>
                    <ReactionChips summary={summary} onReact={react} />
                    <ReactionPicker reactions={reactions} onReact={react} />
                    <button
                        type="button"
                        onClick={() => onReply(message)}
                        aria-label="Reply"
                        className="rounded-full p-1 text-zinc-600 opacity-100 transition hover:bg-zinc-800 hover:text-zinc-300 focus-visible:ring-2 focus-visible:ring-red-500/40 sm:opacity-0 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100"
                    >
                        <CornerUpLeft className="size-3" />
                    </button>
                    {own && (
                        <button
                            type="button"
                            onClick={() => router.delete(`/messages/${message.id}`, { preserveScroll: true })}
                            aria-label="Delete message"
                            className="rounded-full p-1 text-zinc-600 opacity-100 transition hover:bg-zinc-800 hover:text-red-300 focus-visible:ring-2 focus-visible:ring-red-500/40 sm:opacity-0 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100"
                        >
                            <Trash2 className="size-3" />
                        </button>
                    )}
                </div>
            </div>
        </article>
    );
}

function ReactionChips({
    summary,
    onReact,
}: {
    summary: Array<[string, { count: number; mine: boolean }]>;
    onReact: (key: string) => void;
}) {
    return (
        <>
            {summary.map(([key, { count, mine }]) => {
                const reaction = REACTIONS[key];
                const Icon = reaction?.icon ?? Eye;

                return (
                    <button
                        key={key}
                        type="button"
                        onClick={() => onReact(key)}
                        aria-label={`${reaction?.label ?? key} (${count})${mine ? ', yours' : ''}`}
                        aria-pressed={mine}
                        className={`flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[11px] ring-1 ring-inset transition ${
                            mine
                                ? 'bg-red-500/10 text-red-300 ring-red-500/30'
                                : 'bg-zinc-800/60 text-zinc-400 ring-zinc-700/50 hover:bg-zinc-800'
                        }`}
                    >
                        <Icon className="size-3" />
                        {count}
                    </button>
                );
            })}
        </>
    );
}

function ReactionPicker({ reactions, onReact }: { reactions: string[]; onReact: (key: string) => void }) {
    return (
        <details className="relative">
            <summary
                aria-label="Add a reaction"
                className="cursor-pointer list-none rounded-full p-1 text-zinc-600 transition hover:bg-zinc-800 hover:text-zinc-300 focus-visible:ring-2 focus-visible:ring-red-500/40"
            >
                <Plus className="size-3" />
            </summary>
            <div className="absolute bottom-full left-0 z-10 mb-1 flex gap-1 rounded-lg border border-zinc-700 bg-zinc-900 p-1 shadow-lg">
                {reactions.map((key) => {
                    const reaction = REACTIONS[key];
                    const Icon = reaction?.icon ?? Eye;

                    return (
                        <button
                            key={key}
                            type="button"
                            onClick={() => onReact(key)}
                            aria-label={reaction?.label ?? key}
                            className="rounded p-1 text-zinc-400 transition hover:bg-zinc-800 hover:text-zinc-100"
                        >
                            <Icon className="size-4" />
                        </button>
                    );
                })}
            </div>
        </details>
    );
}

function Composer({
    conversation,
    mentionables,
    replyTo,
    announcing,
    setAnnouncing,
    canAnnounce,
    onSent,
}: {
    conversation: Conversation;
    mentionables: Array<{ id: number; name: string; username?: string | null; avatar_path?: string | null }>;
    replyTo: Message | null;
    announcing: boolean;
    setAnnouncing: (value: boolean) => void;
    canAnnounce: boolean;
    onSent: () => void;
}) {
    const { data, setData, post, processing, errors, reset } = useForm({ body: '', parent_id: '' });
    const textareaRef = useRef<HTMLTextAreaElement>(null);
    const [mentionQuery, setMentionQuery] = useState<string | null>(null);

    useEffect(() => {
        setData('parent_id', replyTo ? String(replyTo.id) : '');
    }, [replyTo]);
    const [mentionIndex, setMentionIndex] = useState(0);

    const suggestions = useMemo(() => {
        if (mentionQuery === null) return [];
        const query = mentionQuery.toLowerCase();

        return mentionables.filter((user) => user.username?.toLowerCase().includes(query)).slice(0, 6);
    }, [mentionQuery, mentionables]);

    function detectMention(value: string, caret: number) {
        const before = value.slice(0, caret);
        const match = before.match(/@([a-zA-Z0-9_.-]*)$/);
        setMentionQuery(match ? match[1] : null);
        setMentionIndex(0);
    }

    function insertMention(username: string) {
        const textarea = textareaRef.current;
        const caret = textarea?.selectionStart ?? data.body.length;
        const before = data.body.slice(0, caret).replace(/@[a-zA-Z0-9_.-]*$/, `@${username} `);
        const next = before + data.body.slice(caret);
        setData('body', next);
        setMentionQuery(null);
        requestAnimationFrame(() => textarea?.focus());
    }

    function send() {
        if (announcing) {
            post(`/chat/${conversation.id}/announcements`, {
                onSuccess: () => {
                    reset();
                    onSent();
                },
            });

            return;
        }
        post(`/chat/${conversation.id}/messages`, {
            preserveScroll: true,
            onSuccess: () => {
                reset();
                onSent();
            },
        });
    }

    function onKeyDown(event: React.KeyboardEvent<HTMLTextAreaElement>) {
        if (suggestions.length > 0) {
            if (event.key === 'ArrowDown') {
                event.preventDefault();
                setMentionIndex((index) => (index + 1) % suggestions.length);
                return;
            }
            if (event.key === 'ArrowUp') {
                event.preventDefault();
                setMentionIndex((index) => (index - 1 + suggestions.length) % suggestions.length);
                return;
            }
            if (event.key === 'Enter' || event.key === 'Tab') {
                event.preventDefault();
                const suggestion = suggestions[mentionIndex];
                if (suggestion?.username) insertMention(suggestion.username);
                return;
            }
            if (event.key === 'Escape') {
                setMentionQuery(null);
                return;
            }
        }

        if (event.key === 'Enter' && !event.shiftKey) {
            event.preventDefault();
            if (data.body.trim() !== '' && !processing) send();
        }
    }

    return (
        <form
            onSubmit={(event) => {
                event.preventDefault();
                if (data.body.trim() !== '' && !processing) send();
            }}
            className={`relative rounded-xl border p-2 ${announcing ? 'border-amber-500/40 bg-amber-500/5' : 'border-zinc-800 bg-zinc-900'}`}
        >
            {suggestions.length > 0 && (
                <ul
                    role="listbox"
                    aria-label="Mention suggestions"
                    className="absolute bottom-full left-2 z-20 mb-1 w-64 overflow-hidden rounded-lg border border-zinc-700 bg-zinc-900 shadow-xl"
                >
                    {suggestions.map((user, index) => (
                        <li key={user.id} role="option" aria-selected={index === mentionIndex}>
                            <button
                                type="button"
                                onClick={() => user.username && insertMention(user.username)}
                                className={`flex w-full items-center gap-2 px-2 py-1.5 text-left text-sm transition ${
                                    index === mentionIndex
                                        ? 'bg-zinc-800 text-zinc-100'
                                        : 'text-zinc-400 hover:bg-zinc-800/60'
                                }`}
                            >
                                <Avatar name={user.name} path={user.avatar_path} />
                                <span className="truncate">{user.name}</span>
                                <span className="ml-auto text-xs text-zinc-500">@{user.username}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}

            <div className="flex items-end gap-2">
                <textarea
                    ref={textareaRef}
                    name="body"
                    value={data.body}
                    rows={1}
                    placeholder={
                        announcing
                            ? 'Write an announcement for the whole team…'
                            : 'Message the team…  use @ to mention someone'
                    }
                    aria-label={announcing ? 'Announcement' : 'Message'}
                    onChange={(event) => {
                        setData('body', event.target.value);
                        detectMention(event.target.value, event.target.selectionStart);
                        event.target.style.height = 'auto';
                        event.target.style.height = `${Math.min(event.target.scrollHeight, 160)}px`;
                    }}
                    onKeyDown={onKeyDown}
                    onClick={(event) => detectMention(event.currentTarget.value, event.currentTarget.selectionStart)}
                    className="max-h-40 flex-1 resize-none bg-transparent px-2 py-1.5 text-sm text-zinc-100 outline-none placeholder:text-zinc-600"
                />
                {canAnnounce && (
                    <button
                        type="button"
                        onClick={() => setAnnouncing(!announcing)}
                        aria-pressed={announcing}
                        aria-label="Announcement mode"
                        title="Announcement mode"
                        className={`rounded-lg p-2 transition ${announcing ? 'bg-amber-500/15 text-amber-300' : 'text-zinc-500 hover:bg-zinc-800 hover:text-zinc-300'}`}
                    >
                        <Megaphone className="size-4" />
                    </button>
                )}
                <button
                    type="submit"
                    disabled={processing || data.body.trim() === ''}
                    aria-label="Send"
                    className={`rounded-lg p-2 text-white transition disabled:opacity-40 ${announcing ? 'bg-amber-500 hover:bg-amber-400' : 'bg-red-500 hover:bg-red-400'}`}
                >
                    <Send className="size-4" />
                </button>
            </div>

            <div className="mt-1 flex items-center justify-between px-2 text-[11px] text-zinc-600">
                <span>
                    {replyTo
                        ? 'Replying in thread'
                        : announcing
                          ? 'Announcement visible to everyone'
                          : 'Enter to send · Shift+Enter for a new line · @ to mention'}
                </span>
                {data.body.length > 3500 && <span>{data.body.length}/4000</span>}
            </div>

            {errors.body && <p className="mt-1 px-2 text-xs text-red-400">{errors.body}</p>}
        </form>
    );
}
