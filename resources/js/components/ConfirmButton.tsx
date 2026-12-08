import { useState } from 'react';

// Two-step destructive action: the first click arms it, the second submits.
export default function ConfirmButton({
    children,
    confirmLabel = 'Confirm',
    className = '',
}: {
    children: React.ReactNode;
    confirmLabel?: string;
    className?: string;
}) {
    const [armed, setArmed] = useState(false);

    if (!armed) {
        return (
            <button type="button" onClick={() => setArmed(true)} className={className}>
                {children}
            </button>
        );
    }

    return (
        <span className="inline-flex items-center gap-2">
            <button type="submit" autoFocus className={className}>
                {confirmLabel}
            </button>
            <button
                type="button"
                onClick={() => setArmed(false)}
                className="text-xs text-zinc-500 transition hover:text-zinc-300"
            >
                Cancel
            </button>
        </span>
    );
}
