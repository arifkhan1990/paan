import { Link } from '@inertiajs/react';
import {
    ArrowRight,
    Bell,
    CalendarDays,
    CheckCircle2,
    CircleUser,
    Eye,
    EyeOff,
    IdCard,
    MapPin,
    Printer,
    QrCode,
    Sparkles,
    Ticket,
} from 'lucide-react';
import { QRCodeSVG } from 'qrcode.react';

import AppLayout from '../../components/AppLayout';
import Avatar from '../../components/ui/Avatar';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import PageHeader from '../../components/ui/PageHeader';
import { Progress } from '../../components/ui/Progress';
import { formatDate, formatDateTime, humanize, relativeTime } from '../../lib/utils';
import { useAuth } from '../../components/useAuth';

interface Profile {
    headline?: string | null;
    job_title?: string | null;
    current_company?: string | null;
    completeness?: number;
    is_directory_visible?: boolean;
}

interface Membership {
    status: string;
    member_number?: string | null;
    expires_at?: string | null;
}

interface Notification {
    id: string;
    title: string;
    body?: string | null;
    created_at: string;
}

interface Event {
    id: string;
    title: string;
    starts_at: string;
    venue?: string | null;
    is_online?: boolean;
}

interface Registration {
    id: string;
    status: string;
    qr_token: string;
    ticket_type?: { name: string } | null;
    event?: {
        title: string;
        slug: string;
        starts_at: string;
        venue?: string | null;
        is_online?: boolean;
    } | null;
}

interface Props {
    profile?: Profile | null;
    membership?: Membership | null;
    notifications?: Notification[] | null;
    events?: Event[] | null;
    registrations?: Registration[] | null;
}

const registrationVariants: Record<string, 'success' | 'warning' | 'brand' | 'neutral'> = {
    confirmed: 'success',
    checked_in: 'brand',
    attended: 'brand',
    waitlisted: 'warning',
};

export default function Dashboard({ profile, membership, notifications, events, registrations }: Props) {
    const user = useAuth();
    const completeness = profile?.completeness ?? 0;
    const unread = notifications ?? [];
    const upcoming = events ?? [];
    const passes = registrations ?? [];
    const firstName = user?.name.split(' ')[0] ?? 'there';
    const membershipStatus = membership?.status ? humanize(membership.status) : membership ? 'Pending' : 'Not active';
    const today = new Date().toLocaleDateString('en-GB', {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
    });

    return (
        <AppLayout>
            <PageHeader
                eyebrow={today}
                title={`Welcome back, ${firstName}`}
                description="Your membership, profile, and association activity at a glance."
                actions={
                    <>
                        <Link href="/directory" className={buttonStyles({ variant: 'outline', size: 'sm' })}>
                            Browse directory
                        </Link>
                        <Link href="/profile" className={buttonStyles({ size: 'sm' })}>
                            Edit profile
                            <ArrowRight />
                        </Link>
                    </>
                }
            />

            <div className="mt-8 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <div className="rounded-xl border border-border bg-card p-5 shadow-xs">
                    <div className="flex items-center justify-between">
                        <p className="text-sm text-muted-foreground">Membership</p>
                        <IdCard className="size-4 text-muted-foreground/70" />
                    </div>
                    <div className="mt-2 flex items-center gap-2">
                        <p className="text-2xl font-semibold">{membershipStatus}</p>
                        {membership?.status === 'active' && (
                            <Badge variant="success">
                                <CheckCircle2 className="size-3" /> Active
                            </Badge>
                        )}
                    </div>
                    <p className="mt-1 text-xs text-muted-foreground">
                        {membership?.member_number
                            ? `Member no. ${membership.member_number}`
                            : 'Number issued after verification'}
                    </p>
                </div>

                <div className="rounded-xl border border-border bg-card p-5 shadow-xs">
                    <div className="flex items-center justify-between">
                        <p className="text-sm text-muted-foreground">Profile completion</p>
                        <CircleUser className="size-4 text-muted-foreground/70" />
                    </div>
                    <p className="mt-2 text-2xl font-semibold tabular-nums">{completeness}%</p>
                    <Progress value={completeness} className="mt-3" label="Profile completion" />
                </div>

                <div className="rounded-xl border border-border bg-card p-5 shadow-xs">
                    <div className="flex items-center justify-between">
                        <p className="text-sm text-muted-foreground">Directory visibility</p>
                        {profile?.is_directory_visible ? (
                            <Eye className="size-4 text-muted-foreground/70" />
                        ) : (
                            <EyeOff className="size-4 text-muted-foreground/70" />
                        )}
                    </div>
                    <p className="mt-2 text-2xl font-semibold">
                        {profile?.is_directory_visible ? 'Public' : 'Private'}
                    </p>
                    <p className="mt-1 text-xs text-muted-foreground">
                        {profile?.is_directory_visible
                            ? 'Visible to verified alumni'
                            : 'Hidden from the alumni directory'}
                    </p>
                </div>

                <div className="rounded-xl border border-border bg-card p-5 shadow-xs">
                    <div className="flex items-center justify-between">
                        <p className="text-sm text-muted-foreground">Notifications</p>
                        <Bell className="size-4 text-muted-foreground/70" />
                    </div>
                    <p className="mt-2 text-2xl font-semibold tabular-nums">{unread.length}</p>
                    <p className="mt-1 text-xs text-muted-foreground">
                        {unread.length > 0 ? `Latest ${relativeTime(unread[0]?.created_at)}` : 'You are all caught up'}
                    </p>
                </div>
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-3">
                {/* Profile spotlight */}
                <Card className="lg:col-span-2">
                    <CardHeader className="flex-row items-start justify-between gap-4">
                        <div>
                            <CardTitle>Professional profile</CardTitle>
                            <p className="mt-1 text-sm text-muted-foreground">
                                {[profile?.job_title, profile?.current_company].filter(Boolean).join(' at ') ||
                                    'Add your current role to help alumni find you'}
                            </p>
                        </div>
                        <Link href="/profile" className={buttonStyles({ variant: 'outline', size: 'sm' })}>
                            Manage
                        </Link>
                    </CardHeader>
                    <CardContent>
                        <div className="flex items-start gap-4 rounded-xl bg-muted/50 p-4">
                            <Avatar name={user?.name} size="lg" />
                            <div className="min-w-0">
                                <p className="font-medium">{user?.name ?? 'PAAN member'}</p>
                                <p className="mt-0.5 text-sm text-muted-foreground">
                                    {profile?.headline || 'Your professional headline appears here.'}
                                </p>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Badge variant={profile?.is_directory_visible ? 'success' : 'neutral'}>
                                        {profile?.is_directory_visible ? 'Listed in directory' : 'Private profile'}
                                    </Badge>
                                    <Badge variant="brand">
                                        <Sparkles className="size-3" /> {completeness}% complete
                                    </Badge>
                                </div>
                            </div>
                        </div>

                        {completeness < 100 && (
                            <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-dashed border-border p-4">
                                <p className="text-sm text-muted-foreground">
                                    Add experience, education, and skills to finish your profile.
                                </p>
                                <Link href="/profile" className="text-sm font-medium text-primary hover:underline">
                                    Complete profile →
                                </Link>
                            </div>
                        )}
                    </CardContent>
                </Card>

                {/* Membership card */}
                <Card>
                    <CardHeader>
                        <CardTitle>Digital membership</CardTitle>
                        <p className="text-sm text-muted-foreground">Your association credentials</p>
                    </CardHeader>
                    <CardContent>
                        {membership ? (
                            <dl className="space-y-3 text-sm">
                                <div className="flex items-center justify-between gap-3">
                                    <dt className="text-muted-foreground">Status</dt>
                                    <dd>
                                        <Badge variant={membership.status === 'active' ? 'success' : 'neutral'}>
                                            {membershipStatus}
                                        </Badge>
                                    </dd>
                                </div>
                                <div className="flex items-center justify-between gap-3">
                                    <dt className="text-muted-foreground">Member number</dt>
                                    <dd className="font-medium tabular-nums">
                                        {membership.member_number || 'Pending'}
                                    </dd>
                                </div>
                                <div className="flex items-center justify-between gap-3">
                                    <dt className="text-muted-foreground">Valid until</dt>
                                    <dd className="font-medium">
                                        {membership.expires_at ? formatDate(membership.expires_at) : 'Lifetime'}
                                    </dd>
                                </div>
                            </dl>
                        ) : (
                            <p className="text-sm leading-relaxed text-muted-foreground">
                                No membership record yet. Complete identity verification to receive your digital
                                membership card.
                            </p>
                        )}

                        <div className="mt-5 rounded-lg bg-primary-muted px-3 py-2.5 text-xs leading-relaxed text-primary">
                            Show your member number at association events for fast check-in.
                        </div>
                    </CardContent>
                </Card>

                {/* Events */}
                <Card className="lg:col-span-2">
                    <CardHeader className="flex-row items-center justify-between gap-3">
                        <div>
                            <CardTitle>Upcoming events</CardTitle>
                            <p className="mt-1 text-sm text-muted-foreground">
                                Reunions, seminars, and chapter meetups
                            </p>
                        </div>
                        <Link href="/events" className={buttonStyles({ variant: 'ghost', size: 'sm' })}>
                            All events
                        </Link>
                    </CardHeader>
                    <CardContent className="space-y-1">
                        {upcoming.map((event) => (
                            <Link
                                key={event.id}
                                href="/events"
                                className="flex items-center gap-4 rounded-lg p-3 transition-colors hover:bg-muted/60"
                            >
                                <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
                                    <CalendarDays className="size-4" />
                                </span>
                                <div className="min-w-0 flex-1">
                                    <p className="truncate text-sm font-medium">{event.title}</p>
                                    <p className="mt-0.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                                        <span>{formatDateTime(event.starts_at)}</span>
                                        <span className="inline-flex items-center gap-1">
                                            <MapPin className="size-3" />
                                            {event.is_online ? 'Online' : event.venue || 'Venue TBA'}
                                        </span>
                                    </p>
                                </div>
                                <ArrowRight className="size-4 shrink-0 text-muted-foreground" />
                            </Link>
                        ))}
                        {upcoming.length === 0 && (
                            <p className="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
                                No upcoming events are scheduled.
                            </p>
                        )}
                    </CardContent>
                </Card>

                {/* Event passes */}
                <Card className="lg:col-span-2">
                    <CardHeader className="flex-row items-center justify-between gap-3">
                        <div>
                            <CardTitle>Your event passes</CardTitle>
                            <p className="mt-1 text-sm text-muted-foreground">
                                Registration status and check-in QR codes
                            </p>
                        </div>
                        <Link href="/events" className={buttonStyles({ variant: 'ghost', size: 'sm' })}>
                            Find events
                        </Link>
                    </CardHeader>
                    <CardContent className="space-y-3">
                        {passes.map((registration) => {
                            const event = registration.event;
                            const canCheckIn = ['confirmed', 'checked_in', 'attended'].includes(registration.status);

                            return (
                                <div
                                    key={registration.id}
                                    className="flex flex-col gap-4 rounded-xl border border-border p-4 sm:flex-row sm:items-center"
                                >
                                    <div className="min-w-0 flex-1">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Ticket className="size-4 text-primary" />
                                            <Link
                                                href={event ? `/events/${event.slug}` : '/events'}
                                                className="font-medium hover:text-primary"
                                            >
                                                {event?.title ?? 'Event'}
                                            </Link>
                                            <Badge variant={registrationVariants[registration.status] ?? 'neutral'}>
                                                {humanize(registration.status)}
                                            </Badge>
                                        </div>
                                        <p className="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                                            {event && <span>{formatDateTime(event.starts_at)}</span>}
                                            {event && (
                                                <span className="inline-flex items-center gap-1">
                                                    <MapPin className="size-3" />
                                                    {event.is_online ? 'Online' : event.venue || 'Venue TBA'}
                                                </span>
                                            )}
                                            {registration.ticket_type && <span>{registration.ticket_type.name}</span>}
                                        </p>
                                        <p className="mt-2 text-xs text-muted-foreground">
                                            {registration.status === 'waitlisted'
                                                ? 'You are on the waiting list. We will confirm your place if a spot opens.'
                                                : registration.status === 'checked_in'
                                                  ? 'Checked in. Show this code if event staff ask to scan it again.'
                                                  : 'Show this QR code at the event entrance for check-in.'}
                                        </p>
                                        {canCheckIn && (
                                            <Link
                                                href={`/dashboard/passes/${registration.id}`}
                                                className="mt-2 inline-flex items-center gap-1.5 text-xs font-medium text-primary hover:underline"
                                            >
                                                <Printer className="size-3.5" /> Print pass
                                            </Link>
                                        )}
                                    </div>

                                    {canCheckIn && registration.qr_token ? (
                                        <div className="flex shrink-0 items-center gap-3 rounded-lg bg-white p-2.5 text-slate-900">
                                            <QRCodeSVG value={registration.qr_token} size={92} level="M" />
                                            <span className="hidden max-w-24 text-[11px] leading-snug text-slate-600 sm:block">
                                                <QrCode className="mb-1 size-4" />
                                                Scan at the entrance
                                            </span>
                                        </div>
                                    ) : (
                                        <div className="flex shrink-0 items-center gap-2 rounded-lg border border-dashed border-border px-3 py-4 text-xs text-muted-foreground">
                                            <QrCode className="size-4" /> QR code after confirmation
                                        </div>
                                    )}
                                </div>
                            );
                        })}
                        {passes.length === 0 && (
                            <p className="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
                                No active event registrations. Browse events to reserve your place.
                            </p>
                        )}
                    </CardContent>
                </Card>

                {/* Notifications */}
                <Card>
                    <CardHeader className="flex-row items-center justify-between gap-3">
                        <CardTitle>Notifications</CardTitle>
                        <Badge variant="neutral">{unread.length}</Badge>
                    </CardHeader>
                    <CardContent className="space-y-4">
                        {unread.map((notification) => (
                            <div key={notification.id} className="flex gap-3">
                                <span className="mt-1 grid size-7 shrink-0 place-items-center rounded-full bg-primary-muted text-primary">
                                    <Bell className="size-3.5" />
                                </span>
                                <div className="min-w-0">
                                    <p className="text-sm font-medium leading-snug">{notification.title}</p>
                                    {notification.body && (
                                        <p className="mt-0.5 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                                            {notification.body}
                                        </p>
                                    )}
                                    <p className="mt-1 text-[11px] text-muted-foreground/70">
                                        {relativeTime(notification.created_at)}
                                    </p>
                                </div>
                            </div>
                        ))}
                        {unread.length === 0 && (
                            <p className="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
                                You have no notifications.
                            </p>
                        )}
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
