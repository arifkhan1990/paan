import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Brand from './Brand';
import ThemeToggle from './ThemeToggle';

interface AuthLayoutProps {
    eyebrow?: string;
    title: string;
    description: string;
    children: ReactNode;
    footer?: ReactNode;
}

const assurances = [
    'Every account is reviewed by the membership office.',
    'Personal contact details stay private by default.',
    'Verification, not registration, unlocks the member portal.',
];

export default function AuthLayout({ eyebrow, title, description, children, footer }: AuthLayoutProps) {
    return (
        <div className="grid min-h-screen bg-background lg:grid-cols-[1.05fr_1fr]">
            <aside className="relative hidden overflow-hidden bg-sidebar p-12 lg:flex lg:flex-col lg:justify-between">
                <div
                    className="pointer-events-none absolute inset-0 opacity-30 [background-image:radial-gradient(circle_at_15%_10%,rgba(52,211,153,0.45),transparent_40%),radial-gradient(circle_at_85%_85%,rgba(16,185,129,0.25),transparent_45%)]"
                    aria-hidden
                />
                <div className="relative">
                    <Brand inverted />
                </div>

                <div className="relative max-w-md">
                    <p className="font-display text-3xl leading-snug text-white sm:text-4xl">
                        A verified network for Primeasia’s CSE &amp; CSIT graduates.
                    </p>
                    <ul className="mt-8 space-y-4 border-t border-white/10 pt-6">
                        {assurances.map((item) => (
                            <li key={item} className="flex gap-3 text-sm leading-relaxed text-white/70">
                                <span className="mt-1.5 size-1.5 shrink-0 rounded-full bg-emerald-400" />
                                {item}
                            </li>
                        ))}
                    </ul>
                </div>

                <p className="relative text-xs text-white/60">
                    Need help?{' '}
                    <Link href="/contact" className="text-white underline-offset-4 hover:underline">
                        Contact the association
                    </Link>
                </p>
            </aside>

            <main className="flex flex-col">
                <div className="flex h-16 items-center justify-between px-5 sm:px-8 lg:px-12">
                    <div className="lg:hidden">
                        <Brand />
                    </div>
                    <div className="hidden text-xs text-muted-foreground lg:block">Primeasia Alumni Network</div>
                    <ThemeToggle />
                </div>

                <div className="flex flex-1 items-center justify-center px-5 py-10 sm:px-8 lg:px-12">
                    <div className="w-full max-w-sm">
                        {eyebrow && (
                            <span className="inline-flex items-center gap-1.5 rounded-full bg-primary-muted px-3 py-1 text-xs font-medium text-primary">
                                {eyebrow}
                            </span>
                        )}
                        <h1 className="mt-5 text-3xl font-semibold tracking-tight">{title}</h1>
                        <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{description}</p>

                        <div className="mt-8">{children}</div>

                        {footer && (
                            <div className="mt-8 border-t border-border pt-6 text-sm text-muted-foreground">
                                {footer}
                            </div>
                        )}

                        <p className="mt-6 text-center text-xs text-muted-foreground">
                            <Link href="/" className="font-medium text-foreground hover:text-primary">
                                ← Back to the public site
                            </Link>
                        </p>
                    </div>
                </div>
            </main>
        </div>
    );
}
