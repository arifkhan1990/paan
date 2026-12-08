import { Head, Link } from '@inertiajs/react';
import { ArrowUpRight, CalendarDays, MapPin, Video } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/PageHeader';
import { formatDay, formatDateTime, humanize } from '../../lib/utils';

interface Event {
    id: string;
    title: string;
    slug: string;
    description: string;
    type: string;
    starts_at: string;
    ends_at?: string | null;
    venue?: string | null;
    is_online?: boolean;
    status: string;
    chapter?: { name: string; slug: string } | null;
}

interface Props {
    events?: {
        data?: Event[] | null;
        total?: number;
        current_page?: number;
        last_page?: number;
        prev_page_url?: string | null;
        next_page_url?: string | null;
    } | null;
}

export default function Events({ events }: Props) {
    const items = events?.data ?? [];
    const total = events?.total ?? items.length;

    return (
        <PublicLayout>
            <Head title="Events & reunions · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Events</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">Meet in person, again</h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        Reunions, seminars, chapter meetups, and webinars for Primeasia CSE &amp; CSIT graduates.
                    </p>
                    <p className="mt-2 text-xs text-muted-foreground">
                        {total} upcoming {total === 1 ? 'event' : 'events'}
                    </p>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                {items.length === 0 ? (
                    <EmptyState
                        icon={<CalendarDays />}
                        title="No upcoming events"
                        description="The next reunion or chapter meetup will appear here once it is published."
                        action={
                            <Link href="/contact" className={buttonStyles({ variant: 'outline' })}>
                                Suggest an event
                            </Link>
                        }
                    />
                ) : (
                    <div className="space-y-4">
                        {items.map((event) => {
                            const day = formatDay(event.starts_at);

                            return (
                                <article
                                    key={event.id}
                                    className="grid gap-5 rounded-xl border border-border bg-card p-5 shadow-xs sm:grid-cols-[84px_1fr_auto] sm:items-center sm:p-6"
                                >
                                    <div className="flex size-[84px] flex-col items-center justify-center rounded-lg bg-primary-muted text-primary">
                                        <span className="text-2xl font-semibold">{day.day}</span>
                                        <span className="text-[11px] font-semibold tracking-[0.14em]">
                                            {day.month} {day.year}
                                        </span>
                                    </div>

                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Badge variant="brand">{humanize(event.type)}</Badge>
                                            <span className="text-xs text-muted-foreground">
                                                {formatDateTime(event.starts_at)}
                                            </span>
                                        </div>
                                        <h2 className="mt-2 text-lg font-semibold leading-snug">
                                            <Link href={`/events/${event.slug}`} className="hover:text-primary">
                                                {event.title}
                                            </Link>
                                        </h2>
                                        <p className="mt-1.5 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                                            {event.description}
                                        </p>
                                        <div className="mt-3 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
                                            <span className="inline-flex items-center gap-1.5">
                                                {event.is_online ? (
                                                    <Video className="size-3.5" />
                                                ) : (
                                                    <MapPin className="size-3.5" />
                                                )}
                                                {event.is_online ? 'Online' : event.venue || 'Venue to be announced'}
                                            </span>
                                            {event.chapter && (
                                                <Link
                                                    href={`/chapters/${event.chapter.slug}`}
                                                    className="hover:text-primary"
                                                >
                                                    {event.chapter.name} chapter
                                                </Link>
                                            )}
                                        </div>
                                    </div>

                                    <Link
                                        href={`/events/${event.slug}`}
                                        className={buttonStyles({
                                            variant: 'outline',
                                            size: 'sm',
                                            className: 'justify-self-start sm:justify-self-end',
                                        })}
                                    >
                                        Details <ArrowUpRight />
                                    </Link>
                                </article>
                            );
                        })}
                    </div>
                )}

                {(events?.last_page ?? 1) > 1 && (
                    <nav className="mt-10 flex items-center justify-between gap-4" aria-label="Event pagination">
                        {events?.prev_page_url ? (
                            <Link
                                href={events.prev_page_url}
                                className={buttonStyles({ variant: 'outline', size: 'sm' })}
                            >
                                Newer events
                            </Link>
                        ) : (
                            <span />
                        )}
                        <span className="text-xs text-muted-foreground">
                            Page {events?.current_page} of {events?.last_page}
                        </span>
                        {events?.next_page_url ? (
                            <Link
                                href={events.next_page_url}
                                className={buttonStyles({ variant: 'outline', size: 'sm' })}
                            >
                                Older events
                            </Link>
                        ) : (
                            <span />
                        )}
                    </nav>
                )}
            </section>
        </PublicLayout>
    );
}
