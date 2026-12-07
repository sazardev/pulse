import { usePage } from '@inertiajs/react';

import type { SharedProps } from '../types';

const labels: Record<string, string> = {
    google: 'Google',
    github: 'GitHub',
    microsoft: 'Microsoft',
};

export default function SocialButtons() {
    const { socialProviders = [] } = usePage<SharedProps>().props;

    if (socialProviders.length === 0) return null;

    return (
        <div className="mt-4 space-y-2">
            <div className="flex items-center gap-2 text-xs text-zinc-600">
                <span className="h-px flex-1 bg-zinc-800" />
                or
                <span className="h-px flex-1 bg-zinc-800" />
            </div>
            {socialProviders.map((provider) => (
                <a
                    key={provider}
                    href={`/auth/${provider}/redirect`}
                    className="block rounded-lg border border-zinc-800 px-3 py-2 text-center text-sm text-zinc-300 transition hover:bg-zinc-900"
                >
                    Continue with {labels[provider] ?? provider}
                </a>
            ))}
        </div>
    );
}
