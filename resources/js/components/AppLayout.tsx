import { Link, usePage } from '@inertiajs/react';
import {
    Bell,
    Briefcase,
    CalendarDays,
    ChevronRight,
    Globe2,
    GraduationCap,
    LayoutDashboard,
    LogOut,
    Menu,
    MessagesSquare,
    ShieldCheck,
    UserRound,
    Users,
    X,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';

import Brand from './Brand';
import ThemeToggle from './ThemeToggle';
import Avatar from './ui/Avatar';
import { useAuth } from './useAuth';
import { cn } from '../lib/utils';

const groups = [
    {
        title: 'Workspace',
        items: [
            { href: '/dashboard', label: 'Overview', icon: LayoutDashboard },
            { href: '/directory', label: 'Alumni directory', icon: Users },
            { href: '/feed', label: 'Community feed', icon: MessagesSquare },
        ],
    },
    {
        title: 'Programmes',
        items: [
            { href: '/events', label: 'Events', icon: CalendarDays },
            { href: '/careers', label: 'Career board', icon: Briefcase },
            { href: '/mentorship', label: 'Mentorship', icon: GraduationCap },
            { href: '/chapters', label: 'Global chapters', icon: Globe2 },
        ],
    },
    {
        title: 'Account',
        items: [
            { href: '/profile', label: 'My profile', icon: UserRound },
            { href: '/admin', label: 'Administration', icon: ShieldCheck },
        ],
    },
];

const pageTitles: Record<string, string> = Object.fromEntries(
    groups.flatMap((group) => group.items.map((item) => [item.href, item.label])),
);

function isActive(current: string, href: string): boolean {
    const path = current.split('?')[0].replace(/\/+$/, '') || '/';
    return path === href;
}

function SidebarContent({ onNavigate }: { onNavigate?: () => void }) {
    const user = useAuth();
    const { url } = usePage();

    return (
        <div className="flex h-full flex-col">
            <div className="flex h-16 items-center border-b border-sidebar-border px-5">
                <Brand inverted />
            </div>

            <nav className="flex-1 space-y-6 overflow-y-auto px-3 py-5">
                {groups.map((group) => (
                    <div key={group.title}>
                        <p className="px-2.5 pb-2 text-[11px] font-semibold uppercase tracking-[0.14em] text-sidebar-muted/80">
                            {group.title}
                        </p>
                        <ul className="space-y-0.5">
                            {group.items.map((item) => {
                                const active = isActive(url, item.href);
                                const Icon = item.icon;

                                return (
                                    <li key={item.href}>
                                        <Link
                                            href={item.href}
                                            onClick={onNavigate}
                                            aria-current={active ? 'page' : undefined}
                                            className={cn(
                                                'flex items-center gap-3 rounded-lg px-2.5 py-2 text-sm transition-colors',
                                                active
                                                    ? 'bg-sidebar-active font-medium text-sidebar-foreground'
                                                    : 'text-sidebar-muted hover:bg-white/5 hover:text-sidebar-foreground',
                                            )}
                                        >
                                            <Icon
                                                className={cn('size-4', active ? 'text-emerald-300' : 'opacity-80')}
                                            />
                                            <span className="truncate">{item.label}</span>
                                            {active && <ChevronRight className="ml-auto size-3.5 text-sidebar-muted" />}
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    </div>
                ))}
            </nav>

            <div className="border-t border-sidebar-border p-3">
                {user ? (
                    <div className="flex items-center gap-3 rounded-lg bg-white/[0.04] p-2.5">
                        <Avatar
                            name={user.name}
                            size="sm"
                            className="bg-white/10 text-sidebar-foreground ring-white/10"
                        />
                        <div className="min-w-0 flex-1">
                            <p className="truncate text-[13px] font-medium text-sidebar-foreground">{user.name}</p>
                            <p className="truncate text-[11px] text-sidebar-muted">{user.email}</p>
                        </div>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            aria-label="Sign out"
                            title="Sign out"
                            className="grid size-8 place-items-center rounded-md text-sidebar-muted transition-colors hover:bg-white/10 hover:text-sidebar-foreground"
                        >
                            <LogOut className="size-4" />
                        </Link>
                    </div>
                ) : (
                    <Link
                        href="/login"
                        className="block rounded-lg bg-white/10 px-3 py-2 text-center text-sm text-white"
                    >
                        Sign in
                    </Link>
                )}
            </div>
        </div>
    );
}

function UserMenu() {
    const user = useAuth();
    const [open, setOpen] = useState(false);

    if (!user) return null;

    return (
        <div className="relative">
            <button
                type="button"
                onClick={() => setOpen((value) => !value)}
                aria-expanded={open}
                aria-haspopup="menu"
                className="flex items-center gap-2 rounded-lg border border-border bg-card p-1 pr-2.5 text-left shadow-xs transition-colors hover:bg-muted"
            >
                <Avatar name={user.name} size="sm" />
                <span className="hidden text-[13px] font-medium sm:block">{user.name}</span>
            </button>

            {open && (
                <>
                    <button
                        type="button"
                        aria-hidden
                        tabIndex={-1}
                        onClick={() => setOpen(false)}
                        className="fixed inset-0 z-40 cursor-default"
                    />
                    <div
                        role="menu"
                        className="animate-fade absolute right-0 z-50 mt-2 w-60 overflow-hidden rounded-xl border border-border bg-card shadow-lg"
                    >
                        <div className="border-b border-border px-4 py-3">
                            <p className="truncate text-sm font-medium">{user.name}</p>
                            <p className="truncate text-xs text-muted-foreground">{user.email}</p>
                        </div>
                        <div className="p-1.5">
                            <Link
                                href="/profile"
                                onClick={() => setOpen(false)}
                                className="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
                            >
                                <UserRound className="size-4" /> My profile
                            </Link>
                            <Link
                                href="/dashboard"
                                onClick={() => setOpen(false)}
                                className="flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
                            >
                                <Bell className="size-4" /> Notifications
                            </Link>
                        </div>
                        <div className="border-t border-border p-1.5">
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-sm text-muted-foreground hover:bg-muted hover:text-foreground"
                            >
                                <LogOut className="size-4" /> Sign out
                            </Link>
                        </div>
                    </div>
                </>
            )}
        </div>
    );
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { url } = usePage();
    const [menuOpen, setMenuOpen] = useState(false);
    const current = pageTitles[url.split('?')[0].replace(/\/+$/, '') || '/dashboard'] ?? 'Member portal';

    return (
        <div className="min-h-screen bg-background">
            <aside className="fixed inset-y-0 left-0 z-30 hidden w-[264px] bg-sidebar lg:block">
                <SidebarContent />
            </aside>

            {menuOpen && (
                <div className="fixed inset-0 z-50 lg:hidden">
                    <button
                        type="button"
                        aria-label="Close navigation"
                        onClick={() => setMenuOpen(false)}
                        className="absolute inset-0 bg-black/50 backdrop-blur-sm"
                    />
                    <aside className="animate-fade absolute inset-y-0 left-0 w-[280px] bg-sidebar shadow-2xl">
                        <button
                            type="button"
                            aria-label="Close navigation"
                            onClick={() => setMenuOpen(false)}
                            className="absolute right-3 top-4 grid size-8 place-items-center rounded-md text-sidebar-muted hover:bg-white/10 hover:text-sidebar-foreground"
                        >
                            <X className="size-4" />
                        </button>
                        <SidebarContent onNavigate={() => setMenuOpen(false)} />
                    </aside>
                </div>
            )}

            <div className="lg:pl-[264px]">
                <header className="sticky top-0 z-20 border-b border-border bg-background/85 backdrop-blur-md">
                    <div className="flex h-16 items-center gap-3 px-4 sm:px-6">
                        <button
                            type="button"
                            onClick={() => setMenuOpen(true)}
                            aria-label="Open navigation"
                            className="grid size-9 place-items-center rounded-lg border border-border bg-card text-muted-foreground shadow-xs lg:hidden"
                        >
                            <Menu className="size-4" />
                        </button>

                        <div className="hidden min-w-0 items-center gap-2 text-sm text-muted-foreground sm:flex">
                            <Link href="/dashboard" className="hover:text-foreground">
                                Member portal
                            </Link>
                            <span className="text-border">/</span>
                            <span className="truncate font-medium text-foreground">{current}</span>
                        </div>

                        <div className="ml-auto flex items-center gap-2">
                            <span
                                className={cn(
                                    'hidden items-center gap-1.5 rounded-full border border-emerald-600/20 bg-emerald-500/10 px-3 py-1 text-xs font-medium text-emerald-700 sm:inline-flex dark:text-emerald-300',
                                )}
                            >
                                <ShieldCheck className="size-3.5" /> Verified network
                            </span>
                            <ThemeToggle />
                            <UserMenu />
                        </div>
                    </div>
                </header>

                <main className="mx-auto w-full max-w-6xl px-4 py-7 sm:px-6 sm:py-9">{children}</main>

                <footer className="mx-auto w-full max-w-6xl px-4 pb-8 sm:px-6">
                    <div className="flex flex-col gap-2 border-t border-border pt-5 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
                        <p>Primeasia Alumni Network · Connect. Collaborate. Contribute.</p>
                        <p>Association-owned platform</p>
                    </div>
                </footer>
            </div>
        </div>
    );
}
