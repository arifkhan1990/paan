import { Link } from '@inertiajs/react';
import { ArrowUpRight, Menu, X } from 'lucide-react';
import { useState } from 'react';

import { buttonStyles } from './ui/Button';
import Brand from './Brand';
import ThemeToggle from './ThemeToggle';
import { useAuth } from './useAuth';
import { cn } from '../lib/utils';

const navigation = [
    { href: '/about', label: 'About' },
    { href: '/events', label: 'Events' },
    { href: '/chapters', label: 'Chapters' },
    { href: '/news', label: 'News' },
    { href: '/alumni', label: 'Alumni' },
    { href: '/gallery', label: 'Gallery' },
    { href: '/contact', label: 'Contact' },
];

const footerLinks = [
    {
        title: 'Network',
        links: [
            { href: '/alumni', label: 'Alumni directory' },
            { href: '/events', label: 'Events & reunions' },
            { href: '/chapters', label: 'Global chapters' },
            { href: '/gallery', label: 'Gallery' },
        ],
    },
    {
        title: 'Association',
        links: [
            { href: '/about', label: 'About PAAN' },
            { href: '/news', label: 'News & notices' },
            { href: '/contact', label: 'Contact us' },
            { href: '/register', label: 'Join the network' },
        ],
    },
];

export default function PublicLayout({ children }: { children: React.ReactNode }) {
    const user = useAuth();
    const [open, setOpen] = useState(false);

    return (
        <div className="flex min-h-screen flex-col bg-background">
            <header className="sticky top-0 z-40 border-b border-border/70 bg-background/80 backdrop-blur-md">
                <div className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between gap-6 px-5 sm:px-6">
                    <Brand />

                    <nav className="hidden items-center gap-7 text-sm text-muted-foreground lg:flex">
                        {navigation.map((item) => (
                            <a key={item.href} href={item.href} className="transition-colors hover:text-foreground">
                                {item.label}
                            </a>
                        ))}
                    </nav>

                    <div className="hidden items-center gap-2 lg:flex">
                        <ThemeToggle />
                        {user ? (
                            <Link href="/dashboard" className={buttonStyles({ size: 'sm' })}>
                                Go to portal
                                <ArrowUpRight />
                            </Link>
                        ) : (
                            <>
                                <Link
                                    href="/login"
                                    className={buttonStyles({
                                        variant: 'ghost',
                                        size: 'sm',
                                        className: 'hover:text-foreground',
                                    })}
                                >
                                    Sign in
                                </Link>
                                <Link href="/register" className={buttonStyles({ size: 'sm' })}>
                                    Join the network
                                </Link>
                            </>
                        )}
                    </div>

                    <div className="flex items-center gap-2 lg:hidden">
                        <ThemeToggle />
                        <button
                            type="button"
                            aria-label={open ? 'Close menu' : 'Open menu'}
                            aria-expanded={open}
                            onClick={() => setOpen((value) => !value)}
                            className="grid size-9 place-items-center rounded-lg border border-border bg-card text-muted-foreground shadow-xs"
                        >
                            {open ? <X className="size-4" /> : <Menu className="size-4" />}
                        </button>
                    </div>
                </div>

                {open && (
                    <div className="animate-fade border-t border-border bg-background lg:hidden">
                        <nav className="mx-auto flex max-w-6xl flex-col gap-1 px-5 py-4 text-sm">
                            {navigation.map((item) => (
                                <a
                                    key={item.href}
                                    href={item.href}
                                    onClick={() => setOpen(false)}
                                    className="rounded-lg px-3 py-2.5 text-muted-foreground hover:bg-muted hover:text-foreground"
                                >
                                    {item.label}
                                </a>
                            ))}
                            <div className="mt-2 grid gap-2 border-t border-border pt-4">
                                {user ? (
                                    <a href="/dashboard" className={buttonStyles({ className: 'w-full' })}>
                                        Go to portal
                                    </a>
                                ) : (
                                    <>
                                        <a
                                            href="/login"
                                            className={buttonStyles({ variant: 'outline', className: 'w-full' })}
                                        >
                                            Sign in
                                        </a>
                                        <a href="/register" className={buttonStyles({ className: 'w-full' })}>
                                            Join the network
                                        </a>
                                    </>
                                )}
                            </div>
                        </nav>
                    </div>
                )}
            </header>

            <main className="flex-1">{children}</main>

            <footer className="border-t border-border bg-card">
                <div className="mx-auto grid w-full max-w-6xl gap-10 px-5 py-14 sm:px-6 lg:grid-cols-[1.4fr_1fr_1fr]">
                    <div className="max-w-sm space-y-4">
                        <Brand />
                        <p className="text-sm leading-relaxed text-muted-foreground">
                            An association-owned platform built for Primeasia graduates. Connect with classmates, grow
                            your career, and contribute to the next generation.
                        </p>
                        <p className="text-xs text-muted-foreground">
                            CSE &amp; CSIT alumni · Expanding across every department
                        </p>
                    </div>

                    {footerLinks.map((column) => (
                        <div key={column.title}>
                            <p className="text-xs font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                                {column.title}
                            </p>
                            <ul className="mt-4 space-y-2.5 text-sm">
                                {column.links.map((link) => (
                                    <li key={link.href}>
                                        <Link
                                            href={link.href}
                                            className="text-foreground/80 transition-colors hover:text-primary"
                                        >
                                            {link.label}
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    ))}
                </div>

                <div className="border-t border-border">
                    <div className="mx-auto flex w-full max-w-6xl flex-col gap-2 px-5 py-6 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-6">
                        <p>© {new Date().getFullYear()} Primeasia Alumni Network. All rights reserved.</p>
                        <p className={cn('flex items-center gap-2')}>
                            <span className="inline-block size-1.5 rounded-full bg-emerald-500" />
                            Independent, member-governed association
                        </p>
                    </div>
                </div>
            </footer>
        </div>
    );
}
