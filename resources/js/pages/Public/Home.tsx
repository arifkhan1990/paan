import { Link } from '@inertiajs/react';
import {
    ArrowRight,
    ArrowUpRight,
    Briefcase,
    CalendarDays,
    GraduationCap,
    Globe2,
    MapPin,
    ShieldCheck,
    Sparkles,
    Users,
} from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { formatDay, formatDateTime } from '../../lib/utils';
import { useAuth } from '../../components/useAuth';

interface Article {
    id: string;
    title: string;
    slug: string;
    excerpt?: string | null;
    published_at?: string | null;
}

interface Event {
    id: string;
    title: string;
    slug: string;
    starts_at: string;
    venue?: string | null;
    is_online?: boolean;
}

interface Props {
    articles: Article[] | null;
    events: Event[] | null;
    statistics: { alumni: number; countries: number; chapters: number };
}

const features = [
    {
        icon: ShieldCheck,
        title: 'Verified membership',
        description:
            'Every profile is reviewed against the university registry, so introductions, mentorship, and referrals start from trust.',
    },
    {
        icon: Globe2,
        title: 'A network without borders',
        description:
            'Chapters connect graduates in Dhaka, London, Toronto, Dubai, and beyond — with one shared professional identity.',
    },
    {
        icon: Users,
        title: 'Governed by alumni',
        description:
            'An association-owned platform with transparent elections, audited finance, and member-led programmes.',
    },
];

const programmes = [
    {
        href: '/mentorship',
        icon: GraduationCap,
        title: 'Mentorship',
        description: 'Guide students and early-career graduates with structured mentoring.',
    },
    {
        href: '/careers',
        icon: Briefcase,
        title: 'Career board',
        description: 'Roles shared by alumni employers, from internships to leadership.',
    },
    {
        href: '/events',
        icon: CalendarDays,
        title: 'Events & reunions',
        description: 'Reunions, seminars, and chapter meetups across the world.',
    },
    {
        href: '/chapters',
        icon: Globe2,
        title: 'Global chapters',
        description: 'Find the alumni community closest to where you live and work.',
    },
];

export default function Home({ articles, events, statistics }: Props) {
    const user = useAuth();
    const upcoming = events ?? [];
    const news = articles ?? [];

    return (
        <PublicLayout>
            {/* Hero */}
            <section className="relative overflow-hidden">
                <div className="pointer-events-none absolute inset-0 bg-grid" aria-hidden />
                <div
                    className="pointer-events-none absolute -top-32 left-1/2 h-[420px] w-[820px] -translate-x-1/2 rounded-full bg-emerald-500/10 blur-3xl"
                    aria-hidden
                />

                <div className="relative mx-auto grid w-full max-w-6xl gap-12 px-5 pb-16 pt-16 sm:px-6 lg:grid-cols-[1.15fr_0.85fr] lg:items-center lg:pb-24 lg:pt-24">
                    <div className="animate-rise">
                        <span className="inline-flex items-center gap-2 rounded-full border border-border bg-card px-3 py-1 text-xs font-medium text-muted-foreground shadow-xs">
                            <span className="relative flex size-2">
                                <span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-60" />
                                <span className="relative inline-flex size-2 rounded-full bg-emerald-500" />
                            </span>
                            Primeasia University · CSE &amp; CSIT alumni
                        </span>

                        <h1 className="mt-6 max-w-2xl text-4xl leading-[1.05] font-semibold tracking-tight text-balance sm:text-5xl lg:text-[62px]">
                            Your degree opened the door.{' '}
                            <span className="font-display text-gradient-brand font-normal italic">
                                This network keeps it open.
                            </span>
                        </h1>

                        <p className="mt-6 max-w-xl text-base leading-relaxed text-muted-foreground sm:text-[17px]">
                            A global professional community for Primeasia graduates. Reconnect with classmates, open
                            doors for the next generation, and take part in the association that represents you.
                        </p>

                        <div className="mt-8 flex flex-wrap items-center gap-3">
                            <Link href={user ? '/dashboard' : '/login'} className={buttonStyles({ size: 'lg' })}>
                                {user ? 'Open member portal' : 'Become a member'}
                                <ArrowRight />
                            </Link>
                            <Link href="/directory" className={buttonStyles({ variant: 'outline', size: 'lg' })}>
                                Explore the directory
                            </Link>
                        </div>

                        <p className="mt-5 flex flex-wrap items-center gap-x-5 gap-y-2 text-xs text-muted-foreground">
                            <span className="inline-flex items-center gap-1.5">
                                <ShieldCheck className="size-3.5 text-emerald-600 dark:text-emerald-400" /> Manually
                                verified alumni
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <Sparkles className="size-3.5 text-emerald-600 dark:text-emerald-400" /> Free to join
                                for graduates
                            </span>
                        </p>
                    </div>

                    {/* Statistics panel */}
                    <div className="animate-rise [animation-delay:120ms]">
                        <div className="relative rounded-2xl border border-border bg-card p-6 shadow-lg shadow-emerald-950/5">
                            <div className="flex items-start justify-between">
                                <div>
                                    <p className="text-xs font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                                        Network at a glance
                                    </p>
                                    <p className="mt-1 text-sm text-muted-foreground">Live membership directory</p>
                                </div>
                                <span className="grid size-10 place-items-center rounded-xl bg-primary text-primary-foreground">
                                    <Globe2 className="size-5" />
                                </span>
                            </div>

                            <dl className="mt-6 grid grid-cols-3 gap-2">
                                {[
                                    { label: 'Alumni', value: statistics.alumni },
                                    { label: 'Countries', value: statistics.countries },
                                    { label: 'Chapters', value: statistics.chapters },
                                ].map((stat) => (
                                    <div key={stat.label} className="rounded-xl bg-muted/60 px-3 py-4 text-center">
                                        <dt className="text-[11px] uppercase tracking-wide text-muted-foreground">
                                            {stat.label}
                                        </dt>
                                        <dd className="mt-1 text-2xl font-semibold tabular-nums">{stat.value}</dd>
                                    </div>
                                ))}
                            </dl>

                            <div className="mt-6 space-y-3">
                                {upcoming.slice(0, 1).map((event) => {
                                    const date = formatDay(event.starts_at);
                                    return (
                                        <div
                                            key={event.id}
                                            className="flex items-center gap-3 rounded-xl border border-border p-3"
                                        >
                                            <div className="grid size-12 shrink-0 place-items-center rounded-lg bg-primary-muted text-primary">
                                                <span className="text-[10px] font-semibold leading-none">
                                                    {date.month}
                                                </span>
                                                <span className="text-lg font-semibold leading-none">{date.day}</span>
                                            </div>
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-medium">{event.title}</p>
                                                <p className="mt-0.5 flex items-center gap-1 truncate text-xs text-muted-foreground">
                                                    <MapPin className="size-3" />
                                                    {event.is_online
                                                        ? 'Online'
                                                        : event.venue || 'Venue to be announced'}
                                                </p>
                                            </div>
                                        </div>
                                    );
                                })}
                                {upcoming.length === 0 && (
                                    <div className="rounded-xl border border-dashed border-border p-4 text-center text-xs text-muted-foreground">
                                        The next association event will be announced here.
                                    </div>
                                )}
                            </div>

                            <div className="mt-5 flex items-center gap-2 border-t border-border pt-4 text-xs text-muted-foreground">
                                <ShieldCheck className="size-3.5 text-emerald-600 dark:text-emerald-400" />
                                Profiles are reviewed before they appear publicly.
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {/* Departments strip */}
            <section className="border-y border-border bg-card/60">
                <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-4 px-5 py-5 text-xs font-medium uppercase tracking-[0.14em] text-muted-foreground sm:px-6">
                    <span>Computer Science &amp; Engineering</span>
                    <span className="hidden sm:inline">Computer Science &amp; IT</span>
                    <span className="hidden md:inline">Business Administration</span>
                    <span className="hidden lg:inline">Electrical &amp; Electronic Engineering</span>
                    <span className="text-primary">Expanding by department</span>
                </div>
            </section>

            {/* About / value */}
            <section id="about" className="mx-auto w-full max-w-6xl scroll-mt-20 px-5 py-16 sm:px-6 lg:py-20">
                <div className="max-w-2xl">
                    <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">Why PAAN</p>
                    <h2 className="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
                        Built for the way alumni actually work
                    </h2>
                    <p className="mt-3 text-muted-foreground">
                        Not another social feed. A professional network with the structure, privacy, and governance a
                        real association needs.
                    </p>
                </div>

                <div className="mt-10 grid gap-4 md:grid-cols-3">
                    {features.map((feature) => {
                        const Icon = feature.icon;
                        return (
                            <div
                                key={feature.title}
                                className="group rounded-xl border border-border bg-card p-6 shadow-xs transition-colors hover:border-primary/30"
                            >
                                <span className="grid size-10 place-items-center rounded-lg bg-primary-muted text-primary">
                                    <Icon className="size-5" />
                                </span>
                                <h3 className="mt-4 font-semibold">{feature.title}</h3>
                                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                                    {feature.description}
                                </p>
                            </div>
                        );
                    })}
                </div>
            </section>

            {/* Programmes */}
            <section id="programmes" className="scroll-mt-20 border-y border-border bg-muted/40">
                <div className="mx-auto w-full max-w-6xl px-5 py-16 sm:px-6 lg:py-20">
                    <div className="flex flex-wrap items-end justify-between gap-4">
                        <div className="max-w-xl">
                            <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">Programmes</p>
                            <h2 className="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
                                Where the network goes to work
                            </h2>
                        </div>
                        <Link
                            href="/login"
                            className="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline"
                        >
                            Access all programmes <ArrowUpRight className="size-4" />
                        </Link>
                    </div>

                    <div className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        {programmes.map((programme) => {
                            const Icon = programme.icon;
                            return (
                                <Link
                                    key={programme.href}
                                    href={programme.href}
                                    className="group flex flex-col rounded-xl border border-border bg-card p-5 shadow-xs transition-all hover:-translate-y-0.5 hover:border-primary/30 hover:shadow-md"
                                >
                                    <span className="grid size-9 place-items-center rounded-lg bg-primary-muted text-primary">
                                        <Icon className="size-4.5" />
                                    </span>
                                    <h3 className="mt-4 text-sm font-semibold">{programme.title}</h3>
                                    <p className="mt-1.5 flex-1 text-sm leading-relaxed text-muted-foreground">
                                        {programme.description}
                                    </p>
                                    <span className="mt-4 inline-flex items-center gap-1 text-xs font-medium text-primary">
                                        Open{' '}
                                        <ArrowRight className="size-3.5 transition-transform group-hover:translate-x-0.5" />
                                    </span>
                                </Link>
                            );
                        })}
                    </div>
                </div>
            </section>

            {/* Events + news */}
            <section id="events" className="mx-auto w-full max-w-6xl scroll-mt-20 px-5 py-16 sm:px-6 lg:py-20">
                <div className="grid gap-10 lg:grid-cols-[1.1fr_0.9fr]">
                    <div>
                        <div className="flex items-end justify-between gap-4">
                            <div>
                                <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">
                                    Calendar
                                </p>
                                <h2 className="mt-2 text-2xl font-semibold tracking-tight">Upcoming events</h2>
                            </div>
                            <Link href="/events" className="text-sm font-medium text-primary hover:underline">
                                View all
                            </Link>
                        </div>

                        <ul className="mt-5 divide-y divide-border overflow-hidden rounded-xl border border-border bg-card shadow-xs">
                            {upcoming.map((event) => {
                                const date = formatDay(event.starts_at);
                                return (
                                    <li key={event.id}>
                                        <Link
                                            href="/events"
                                            className="flex items-center gap-4 p-4 transition-colors hover:bg-muted/50"
                                        >
                                            <div className="grid w-14 shrink-0 place-items-center rounded-lg border border-border bg-muted/50 py-2 text-center">
                                                <span className="text-[10px] font-semibold tracking-wide text-primary">
                                                    {date.month}
                                                </span>
                                                <span className="text-xl font-semibold leading-tight tabular-nums">
                                                    {date.day}
                                                </span>
                                            </div>
                                            <div className="min-w-0 flex-1">
                                                <p className="truncate font-medium">{event.title}</p>
                                                <p className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                                                    <span>{formatDateTime(event.starts_at)}</span>
                                                    <span className="inline-flex items-center gap-1">
                                                        <MapPin className="size-3" />
                                                        {event.is_online
                                                            ? 'Online'
                                                            : event.venue || 'Venue to be announced'}
                                                    </span>
                                                </p>
                                            </div>
                                            <ArrowUpRight className="size-4 shrink-0 text-muted-foreground" />
                                        </Link>
                                    </li>
                                );
                            })}
                            {upcoming.length === 0 && (
                                <li className="p-8 text-center text-sm text-muted-foreground">
                                    No upcoming events have been published yet.
                                </li>
                            )}
                        </ul>
                    </div>

                    <div id="news" className="scroll-mt-20">
                        <div className="flex items-end justify-between gap-4">
                            <div>
                                <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">
                                    Association
                                </p>
                                <h2 className="mt-2 text-2xl font-semibold tracking-tight">Latest news</h2>
                            </div>
                        </div>

                        <div className="mt-5 space-y-3">
                            {news.map((article) => (
                                <article
                                    key={article.id}
                                    className="rounded-xl border border-border bg-card p-5 shadow-xs"
                                >
                                    <div className="flex items-center gap-2">
                                        <Badge variant="brand">News</Badge>
                                        {article.published_at && (
                                            <span className="text-xs text-muted-foreground">
                                                {new Date(article.published_at).toLocaleDateString('en-GB', {
                                                    day: 'numeric',
                                                    month: 'short',
                                                })}
                                            </span>
                                        )}
                                    </div>
                                    <h3 className="mt-3 font-medium leading-snug">{article.title}</h3>
                                    {article.excerpt && (
                                        <p className="mt-1.5 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                                            {article.excerpt}
                                        </p>
                                    )}
                                </article>
                            ))}
                            {news.length === 0 && (
                                <div className="rounded-xl border border-dashed border-border bg-card/50 p-8 text-center text-sm text-muted-foreground">
                                    Association news will appear here once published.
                                </div>
                            )}
                        </div>
                    </div>
                </div>
            </section>

            {/* CTA */}
            <section className="mx-auto w-full max-w-6xl px-5 pb-16 sm:px-6 lg:pb-20">
                <div className="relative overflow-hidden rounded-2xl bg-sidebar px-6 py-12 text-center sm:px-12 sm:py-16">
                    <div
                        className="pointer-events-none absolute inset-0 opacity-20 [background-image:radial-gradient(circle_at_20%_20%,rgba(52,211,153,0.5),transparent_45%),radial-gradient(circle_at_80%_70%,rgba(16,185,129,0.35),transparent_40%)]"
                        aria-hidden
                    />
                    <div className="relative mx-auto max-w-2xl">
                        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-emerald-300">
                            Membership is free
                        </p>
                        <h2 className="mt-4 text-3xl font-semibold tracking-tight text-white sm:text-4xl">
                            The strongest alumni network is the one you actually use.
                        </h2>
                        <p className="mt-3 text-sm leading-relaxed text-white/70 sm:text-base">
                            Verify once, and keep a professional identity that classmates, employers, and mentees can
                            trust for life.
                        </p>
                        <div className="mt-7 flex flex-wrap justify-center gap-3">
                            <Link href="/login" className={buttonStyles({ variant: 'white', size: 'lg' })}>
                                Sign in to your account
                            </Link>
                            <Link
                                href="/directory"
                                className={buttonStyles({
                                    size: 'lg',
                                    className: 'border border-white/20 bg-white/5 text-white hover:bg-white/10',
                                })}
                            >
                                Browse alumni
                            </Link>
                        </div>
                    </div>
                </div>
            </section>
        </PublicLayout>
    );
}
