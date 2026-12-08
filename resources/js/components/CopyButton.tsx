import { Check, Copy } from 'lucide-react';
import { useState } from 'react';

export default function CopyButton({ value }: { value: string }) {
    const [copied, setCopied] = useState(false);

    async function copy() {
        try {
            await navigator.clipboard.writeText(value);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            // The clipboard API needs a secure context; leave the value selectable.
        }
    }

    const Icon = copied ? Check : Copy;

    return (
        <button
            type="button"
            onClick={copy}
            aria-label={copied ? 'Copied' : 'Copy to clipboard'}
            title={copied ? 'Copied' : 'Copy to clipboard'}
            className="rounded-lg p-1.5 text-zinc-500 transition hover:bg-zinc-800 hover:text-zinc-200"
        >
            <Icon className="size-3.5" />
        </button>
    );
}
