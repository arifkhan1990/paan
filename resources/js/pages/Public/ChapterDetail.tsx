import { Head, Link } from '@inertiajs/react';
import { ArrowLeft, CalendarDays, MapPin, Users } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { useAuth } from '../../components/useAuth';
import { formatDateTime, humanize } from '../../lib/utils';

interface Props {
    chapter: {
        id: string;
        name: string;
        slug: string;
        type: string;
        country: string;
        city?: string | null;
        description?: string | null;
        status: string;
    };
    leaders: { name: string; role: string }[];
    members: number;
    events: {
        id: string;
        title: string;
        slug: string;
        starts_at: string;
        venue?: string | null;
        is_online?: boolean;
    }[];
}

export default function ChapterDetail({ chapter, leaders, members, events }: Props) {
    const user = useAuth();

    return (
        <PublicLayout>
            <Head title={`${chapter.name} · PAAN`} />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-5xl px-5 py-14 sm:px-6 lg:py-20">
                    <Link
                        href="/chapters"
                        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-primary"
                    >
                        <ArrowLeft className="size-3.5" /> All chapters
                    </Link>

                    <div className="mt-8 flex flex-wrap items-start justify-between gap-6">
                        <div className="max-w-2xl">
                            <Badge variant="brand">{humanize(chapter.type)} chapter</Badge>
                            <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">{chapter.name}</h1>
                            <p className="mt-3 flex items-center gap-1.5 text-sm text-muted-foreground">
                                <MapPin className="size-4" />
                                {[chapter.city, chapter.country].filter(Boolean).join(', ')}
                            </p>
                            <p className="mt-3 inline-flex items-center gap-1.5 text-sm text-muted-foreground">
                                <Users className="size-4" /> {members} active {members === 1 ? 'member' : 'members'}
                            </p>
                        </div>

                        <Link href={user ? '/dashboard' : '/login'} className={buttonStyles()}>
                            {user ? 'Join from the portal' : 'Sign in to join'}
                        </Link>
                    </div>

                    <p className="mt-8 max-w-3xl whitespace-pre-line text-sm leading-relaxed text-muted-foreground">
                        {chapter.description ||
                            'This chapter brings together Primeasia graduates in the region for professional networking, mentorship, and service.'}
                    </p>
                </div>
            </section>

            <section className="mx-auto grid w-full max-w-5xl gap-10 px-5 py-14 sm:px-6 lg:grid-cols-[0.9fr_1.1fr] lg:py-20">
                <div>
                    <h2 className="text-xl font-semibold tracking-tight">Chapter leadership</h2>
                    {leaders.length === 0 ? (
                        <p className="mt-3 text-sm text-muted-foreground">
                            Leadership is being appointed. Contact the association to volunteer.
                        </p>
                    ) : (
                        <ul className="mt-5 space-y-3">
                            {leaders.map((leader) => (
                                <li
                                    key={leader.name + leader.role}
                                    className="flex items-center gap-3 rounded-xl border border-border bg-card p-4"
                                >
                                    <span className="grid size-10 place-items-center rounded-full bg-primary-muted text-sm font-semibold text-primary">
                                        {leader.name
                                            .split(' ')
                                            .filter(Boolean)
                                            .slice(0, 2)
                                            .map((part) => part[0])
                                            .join('')
                                            .toUpperCase()}
                                    </span>
                                    <div>
                                        <p className="text-sm font-medium">{leader.name}</p>
                                        <p className="text-xs text-muted-foreground">Chapter lead</p>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>

                <div>
                    <h2 className="flex items-center gap-2 text-xl font-semibold tracking-tight">
                        <CalendarDays className="size-5 text-primary" /> Chapter events
                    </h2>
                    {events.length === 0 ? (
                        <p className="mt-3 text-sm text-muted-foreground">No upcoming events for this chapter yet.</p>
                    ) : (
                        <ul className="mt-5 divide-y divide-border rounded-xl border border-border bg-card">
                            {events.map((event) => (
                                <li key={event.id}>
                                    <Link
                                        href={`/events/${event.slug}`}
                                        className="block p-4 transition-colors hover:bg-muted/50"
                                    >
                                        <p className="font-medium">{event.title}</p>
                                        <p className="mt-1 text-xs text-muted-foreground">
                                            {formatDateTime(event.starts_at)}
                                            {event.is_online ? ' · Online' : event.venue ? ` · ${event.venue}` : ''}
                                        </p>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
            </section>
        </PublicLayout>
    );
}
