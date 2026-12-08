import { CalendarDays, Clock, MapPin, Video } from 'lucide-react';
import { useMemo, useState } from 'react';

import AppLayout from '../../components/AppLayout';
import Badge from '../../components/ui/Badge';
import PageHeader, { EmptyState } from '../../components/ui/PageHeader';
import { cn, formatDay, formatDateTime, humanize, relativeTime } from '../../lib/utils';

interface Event {
    id: string;
    title: string;
    description: string;
    type: string;
    starts_at: string;
    ends_at?: string | null;
    venue?: string | null;
    is_online?: boolean;
    status: string;
}

interface Props {
    events: Event[] | null;
}

type Filter = 'all' | 'upcoming' | 'online';

const filters: Array<{ value: Filter; label: string }> = [
    { value: 'all', label: 'All events' },
    { value: 'upcoming', label: 'Upcoming' },
    { value: 'online', label: 'Online' },
];

function statusVariant(status: string): 'success' | 'brand' | 'neutral' | 'warning' {
    if (status === 'registration_open') return 'success';
    if (status === 'published') return 'brand';
    if (status === 'registration_closed') return 'warning';
    return 'neutral';
}

export default function Events({ events }: Props) {
    const all = events ?? [];
    const [filter, setFilter] = useState<Filter>('all');

    const visible = useMemo(() => {
        const now = Date.now();
        return all.filter((event) => {
            if (filter === 'online') return event.is_online;
            if (filter === 'upcoming') return new Date(event.starts_at).getTime() >= now;
            return true;
        });
    }, [all, filter]);

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Programmes"
                title="Events & reunions"
                description="Reunions, seminars, and chapter meetups organised by the association and its global chapters."
                actions={
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 text-xs text-muted-foreground shadow-xs">
                        <CalendarDays className="size-3.5" /> {all.length} scheduled
                    </span>
                }
            />

            <div className="mt-7 flex flex-wrap gap-1.5">
                {filters.map((item) => (
                    <button
                        key={item.value}
                        type="button"
                        onClick={() => setFilter(item.value)}
                        className={cn(
                            'rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors',
                            filter === item.value
                                ? 'border-primary bg-primary text-primary-foreground'
                                : 'border-border bg-card text-muted-foreground hover:bg-muted hover:text-foreground',
                        )}
                    >
                        {item.label}
                    </button>
                ))}
            </div>

            <div className="mt-5 space-y-3">
                {visible.map((event) => {
                    const date = formatDay(event.starts_at);

                    return (
                        <article
                            key={event.id}
                            className="group grid gap-4 rounded-xl border border-border bg-card p-5 shadow-xs transition-colors hover:border-primary/30 sm:grid-cols-[72px_1fr] sm:p-6"
                        >
                            <div className="flex h-20 w-[72px] shrink-0 flex-col items-center justify-center rounded-xl border border-border bg-muted/40">
                                <span className="text-[10px] font-semibold tracking-[0.12em] text-primary">
                                    {date.month}
                                </span>
                                <span className="text-2xl font-semibold leading-tight tabular-nums">{date.day}</span>
                                <span className="text-[10px] text-muted-foreground">{date.year}</span>
                            </div>

                            <div className="min-w-0">
                                <div className="flex flex-wrap items-start justify-between gap-2">
                                    <div>
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Badge variant="brand">{humanize(event.type)}</Badge>
                                            <Badge variant={statusVariant(event.status)}>
                                                {humanize(event.status)}
                                            </Badge>
                                        </div>
                                        <h2 className="mt-2 text-lg font-semibold tracking-tight">{event.title}</h2>
                                    </div>
                                    <span className="text-xs text-muted-foreground">
                                        {relativeTime(event.starts_at)}
                                    </span>
                                </div>

                                <p className="mt-2 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                                    {event.description}
                                </p>

                                <dl className="mt-4 flex flex-wrap gap-x-5 gap-y-2 border-t border-border pt-3 text-xs text-muted-foreground">
                                    <div className="flex items-center gap-1.5">
                                        <Clock className="size-3.5" />
                                        <dt className="sr-only">When</dt>
                                        <dd>{formatDateTime(event.starts_at)}</dd>
                                    </div>
                                    <div className="flex items-center gap-1.5">
                                        {event.is_online ? (
                                            <Video className="size-3.5" />
                                        ) : (
                                            <MapPin className="size-3.5" />
                                        )}
                                        <dt className="sr-only">Where</dt>
                                        <dd>
                                            {event.is_online ? 'Online event' : event.venue || 'Venue to be announced'}
                                        </dd>
                                    </div>
                                </dl>
                            </div>
                        </article>
                    );
                })}
            </div>

            {visible.length === 0 && (
                <EmptyState
                    className="mt-5"
                    icon={<CalendarDays />}
                    title="No events match this view"
                    description="Try another filter, or check back once the next programme is announced."
                />
            )}
        </AppLayout>
    );
}
