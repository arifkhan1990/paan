import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { ArrowLeft, CalendarDays, CheckCircle2, MapPin, Ticket, Video } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Badge from '../../components/ui/Badge';
import Button, { buttonStyles } from '../../components/ui/Button';
import { useAuth } from '../../components/useAuth';
import { formatDateTime, humanize } from '../../lib/utils';

interface TicketType {
    id: string;
    name: string;
    price: string | number;
    currency: string;
    quantity?: number | null;
    sold?: number;
}

interface Props {
    event: {
        id: string;
        title: string;
        slug: string;
        description: string;
        type: string;
        starts_at: string;
        ends_at?: string | null;
        timezone: string;
        venue?: string | null;
        is_online?: boolean;
        capacity?: number | null;
        status: string;
        chapter?: { name: string; slug: string } | null;
        ticket_types?: TicketType[] | null;
    };
    registered?: boolean;
    member?: boolean;
}

interface SharedProps {
    status?: string | null;
    [key: string]: unknown;
}

export default function EventDetail({ event, registered = false, member = false }: Props) {
    const user = useAuth();
    const { status } = usePage<SharedProps>().props;
    const registration = useForm({ ticket_type_id: '' });
    const tickets = event.ticket_types ?? [];
    const registrationOpen = event.status === 'registration_open';

    return (
        <PublicLayout>
            <Head title={`${event.title} · PAAN`} />

            <article className="mx-auto w-full max-w-4xl px-5 py-14 sm:px-6 lg:py-20">
                <Link
                    href="/events"
                    className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-primary"
                >
                    <ArrowLeft className="size-3.5" /> All events
                </Link>

                <header className="mt-8">
                    <div className="flex flex-wrap items-center gap-2">
                        <Badge variant="brand">{humanize(event.type)}</Badge>
                        <Badge variant={registrationOpen ? 'success' : 'neutral'}>{humanize(event.status)}</Badge>
                        {event.chapter && (
                            <Link
                                href={`/chapters/${event.chapter.slug}`}
                                className="text-xs font-medium text-muted-foreground hover:text-primary"
                            >
                                {event.chapter.name} chapter
                            </Link>
                        )}
                    </div>

                    <h1 className="mt-4 text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
                        {event.title}
                    </h1>

                    <dl className="mt-6 grid gap-3 rounded-xl border border-border bg-card p-5 text-sm sm:grid-cols-2">
                        <div className="flex items-start gap-2.5">
                            <CalendarDays className="mt-0.5 size-4 text-primary" />
                            <div>
                                <dt className="text-xs text-muted-foreground">When</dt>
                                <dd className="mt-0.5 font-medium">{formatDateTime(event.starts_at)}</dd>
                                {event.ends_at && (
                                    <dd className="text-xs text-muted-foreground">
                                        Until {formatDateTime(event.ends_at)}
                                    </dd>
                                )}
                            </div>
                        </div>
                        <div className="flex items-start gap-2.5">
                            {event.is_online ? (
                                <Video className="mt-0.5 size-4 text-primary" />
                            ) : (
                                <MapPin className="mt-0.5 size-4 text-primary" />
                            )}
                            <div>
                                <dt className="text-xs text-muted-foreground">Where</dt>
                                <dd className="mt-0.5 font-medium">
                                    {event.is_online ? 'Online' : event.venue || 'Venue to be announced'}
                                </dd>
                                <dd className="text-xs text-muted-foreground">{event.timezone}</dd>
                            </div>
                        </div>
                    </dl>
                </header>

                <div className="mt-10 border-t border-border pt-8">
                    <div className="whitespace-pre-line text-[15px] leading-7 text-foreground/85">
                        {event.description}
                    </div>
                </div>

                {tickets.length > 0 && (
                    <section className="mt-10">
                        <h2 className="flex items-center gap-2 text-lg font-semibold">
                            <Ticket className="size-4 text-primary" /> Tickets
                        </h2>
                        <div className="mt-4 divide-y divide-border rounded-xl border border-border bg-card">
                            {tickets.map((ticket) => (
                                <div key={ticket.id} className="flex items-center justify-between gap-4 p-4 text-sm">
                                    <div>
                                        <p className="font-medium">{ticket.name}</p>
                                        {ticket.quantity != null && (
                                            <p className="text-xs text-muted-foreground">
                                                {Math.max(ticket.quantity - (ticket.sold ?? 0), 0)} remaining
                                            </p>
                                        )}
                                    </div>
                                    <p className="font-semibold">
                                        {Number(ticket.price) === 0 ? 'Free' : `${ticket.currency} ${ticket.price}`}
                                    </p>
                                </div>
                            ))}
                        </div>
                    </section>
                )}

                {registered ? (
                    <div className="mt-10 flex items-start gap-3 rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-6">
                        <CheckCircle2 className="mt-0.5 size-5 shrink-0 text-emerald-600" />
                        <div>
                            <p className="font-medium text-emerald-800 dark:text-emerald-300">You are registered</p>
                            <p className="mt-1 text-sm leading-relaxed text-emerald-700 dark:text-emerald-400">
                                Your registration is confirmed. Open the member portal to view your check-in QR code and
                                manage your registration.
                            </p>
                            <Link
                                href="/dashboard"
                                className={buttonStyles({ variant: 'outline', size: 'sm', className: 'mt-3' })}
                            >
                                Open member portal
                            </Link>
                        </div>
                    </div>
                ) : (
                    <div className="mt-10 rounded-xl border border-border bg-muted/40 p-6">
                        <div className="flex flex-wrap items-start justify-between gap-4">
                            <div className="min-w-0 flex-1">
                                <p className="font-medium">
                                    {registrationOpen ? 'Registration is open' : 'Registration details'}
                                </p>
                                <p className="mt-1 text-sm leading-relaxed text-muted-foreground">
                                    {registrationOpen
                                        ? user && member
                                            ? 'Register below and your check-in QR code will be available in the member portal.'
                                            : user
                                              ? 'An active membership is required to register for events.'
                                              : 'Sign in with a verified membership to register and receive your check-in QR code.'
                                        : 'Registration opens when the organiser publishes the event.'}
                                </p>
                                {status && registrationOpen && (
                                    <p
                                        role="status"
                                        className="mt-3 text-sm font-medium text-emerald-700 dark:text-emerald-300"
                                    >
                                        {status}
                                    </p>
                                )}
                            </div>

                            {!user && registrationOpen && (
                                <Link href="/login" className={buttonStyles()}>
                                    Sign in to register
                                </Link>
                            )}

                            {user && !member && registrationOpen && (
                                <Link href="/verification" className={buttonStyles()}>
                                    Complete verification
                                </Link>
                            )}
                        </div>

                        {registrationOpen && user && member && (
                            <form
                                className="mt-5 flex flex-wrap items-end gap-3 border-t border-border pt-5"
                                onSubmit={(submitEvent) => {
                                    submitEvent.preventDefault();
                                    registration.post(`/events/${event.slug}/register`, { preserveScroll: true });
                                }}
                            >
                                {tickets.length > 0 && (
                                    <label className="min-w-52 flex-1 text-sm">
                                        <span className="mb-1.5 block text-xs font-medium text-muted-foreground">
                                            Ticket type
                                        </span>
                                        <select
                                            value={registration.data.ticket_type_id}
                                            onChange={(changeEvent) =>
                                                registration.setData('ticket_type_id', changeEvent.target.value)
                                            }
                                            className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground shadow-xs focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/30"
                                        >
                                            <option value="">General admission</option>
                                            {tickets.map((ticket) => (
                                                <option key={ticket.id} value={ticket.id}>
                                                    {ticket.name} ·{' '}
                                                    {Number(ticket.price) === 0
                                                        ? 'Free'
                                                        : `${ticket.currency} ${ticket.price}`}
                                                </option>
                                            ))}
                                        </select>
                                    </label>
                                )}

                                <Button type="submit" disabled={registration.processing}>
                                    {registration.processing ? 'Registering…' : 'Register for this event'}
                                </Button>
                            </form>
                        )}

                        {registration.errors.ticket_type_id && (
                            <p className="mt-3 text-xs font-medium text-danger">{registration.errors.ticket_type_id}</p>
                        )}
                    </div>
                )}
            </article>
        </PublicLayout>
    );
}
