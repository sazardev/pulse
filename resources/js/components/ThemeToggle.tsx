import { useEffect, useState } from 'react';

type Theme = 'dark' | 'light';

function currentTheme(): Theme {
    if (typeof document === 'undefined') return 'dark';

    return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
}

export default function ThemeToggle() {
    const [theme, setTheme] = useState<Theme>(currentTheme);

    useEffect(() => {
        document.documentElement.dataset.theme = theme;
        localStorage.setItem('theme', theme);
    }, [theme]);

    return (
        <button
            type="button"
            onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
            aria-label="Toggle theme"
            className="rounded-lg border border-zinc-800 px-2 py-1 text-sm text-zinc-400 transition hover:bg-zinc-900 hover:text-zinc-200"
        >
            {theme === 'dark' ? '☀' : '☾'}
        </button>
    );
}
