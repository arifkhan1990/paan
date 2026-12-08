import { Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

import { cn } from '../lib/utils';

export default function ThemeToggle({ className }: { className?: string }) {
    const [dark, setDark] = useState(false);

    useEffect(() => {
        setDark(document.documentElement.classList.contains('dark'));
    }, []);

    function toggle() {
        const next = !dark;
        setDark(next);
        document.documentElement.classList.toggle('dark', next);

        try {
            localStorage.setItem('paan-theme', next ? 'dark' : 'light');
        } catch {
            /* Private browsing can block storage; the toggle still works for this visit. */
        }
    }

    return (
        <button
            type="button"
            onClick={toggle}
            aria-label={dark ? 'Switch to light appearance' : 'Switch to dark appearance'}
            title={dark ? 'Switch to light appearance' : 'Switch to dark appearance'}
            className={cn(
                'grid size-9 place-items-center rounded-lg border border-border bg-card text-muted-foreground shadow-xs',
                'transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none',
                className,
            )}
        >
            {dark ? <Sun className="size-4" /> : <Moon className="size-4" />}
        </button>
    );
}
