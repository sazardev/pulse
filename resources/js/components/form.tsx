import type { PropsWithChildren } from 'react';

export const inputClass =
    'w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none transition placeholder:text-zinc-600 focus:border-zinc-600 focus:ring-2 focus:ring-red-500/10';

export const buttonClass =
    'w-full rounded-lg bg-red-500 px-3 py-2 text-sm font-medium text-white transition hover:bg-red-400 focus:outline-none focus-visible:ring-2 focus-visible:ring-red-500/40 disabled:opacity-50';

export function Field({ label, error, children }: PropsWithChildren<{ label: string; error?: string }>) {
    return (
        <label className="block">
            <span className="mb-1 block text-sm text-zinc-300">{label}</span>
            {children}
            {error && <span className="mt-1 block text-xs text-red-400">{error}</span>}
        </label>
    );
}

export function Input(props: React.InputHTMLAttributes<HTMLInputElement>) {
    return <input {...props} className={`${inputClass} ${props.className ?? ''}`} />;
}

export function Textarea(props: React.TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return <textarea {...props} className={`${inputClass} resize-y ${props.className ?? ''}`} />;
}

export function Select(props: React.SelectHTMLAttributes<HTMLSelectElement>) {
    return <select {...props} className={`${inputClass} ${props.className ?? ''}`} />;
}

export function Button({
    variant = 'primary',
    className = '',
    children,
    ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'secondary' | 'danger' | 'ghost' }) {
    const variants: Record<string, string> = {
        primary: 'bg-red-500 text-white hover:bg-red-400',
        secondary: 'border border-zinc-700 text-zinc-300 hover:bg-zinc-800',
        danger: 'border border-red-500/40 bg-red-500/10 text-red-300 hover:bg-red-500/20',
        ghost: 'text-zinc-400 hover:text-zinc-200',
    };

    return (
        <button
            {...props}
            className={`inline-flex items-center justify-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition focus:outline-none focus-visible:ring-2 focus-visible:ring-red-500/40 disabled:opacity-50 ${variants[variant]} ${className}`}
        >
            {children}
        </button>
    );
}
