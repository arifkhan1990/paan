import { Link } from '@inertiajs/react';
import { ArrowLeft, CalendarDays, Globe2, MapPin, Printer, QrCode, Ticket } from 'lucide-react';
import { QRCodeSVG } from 'qrcode.react';

import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { formatDateTime, humanize } from '../../lib/utils';

interface Registration {
    id: string;
    status: string;
    qr_token: string;
    ticket_type?: { name: string } | null;
    event?: {
        title: string;
        slug: string;
        type: string;
        starts_at: string;
        ends_at?: string | null;
        timezone?: string | null;
        venue?: string | null;
        is_online?: boolean;
    } | null;
}

interface Member {
    name: string;
    email: string;
    member_number?: string | null;
}

interface Props {
    registration: Registration;
    member: Member;
}

const statusVariants: Record<string, 'success' | 'brand' | 'neutral'> = {
    confirmed: 'success',
    checked_in: 'brand',
    attended: 'brand',
};

export default function EventPass({ registration, member }: Props) {
    const event = registration.event;

    return (
        <div className="min-h-screen bg-muted/40 px-4 py-8 print:min-h-0 print:bg-white print:p-0">
            <div className="mx-auto max-w-3xl">
                <div className="mb-4 flex flex-wrap items-center justify-between gap-3 print:hidden">
                    <Link href="/dashboard" className={buttonStyles({ variant: 'ghost', size: 'sm' })}>
                        <ArrowLeft /> Back to dashboard
                    </Link>
                    <button type="button" onClick={() => window.print()} className={buttonStyles({ size: 'sm' })}>
                        <Printer /> Print / save PDF
                    </button>
                </div>

                <article className="print-pass overflow-hidden rounded-2xl border border-border bg-card shadow-sm [print-color-adjust:exact] print:rounded-none print:border-0 print:shadow-none">
                    <header className="flex flex-wrap items-center justify-between gap-3 bg-sidebar px-6 py-5 text-sidebar-foreground sm:px-8">
                        <div className="flex items-center gap-3">
                            <img
                                src="/media/brand/paan-mark.png"
                                alt="PAAN"
                                width={48}
                                height={48}
                                className="size-12 shrink-0 object-contain drop-shadow-[0_1px_2px_rgba(0,0,0,0.45)]"
                            />
                            <div>
                                <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-sidebar-muted">
                                    Primeasia Alumni Network
                                </p>
                                <p className="mt-1 font-display text-2xl leading-none">Event pass</p>
                            </div>
                        </div>
                        <span className="rounded-full border border-white/20 px-3 py-1 text-xs font-medium">
                            {humanize(registration.status)}
                        </span>
                    </header>

                    <div className="grid gap-8 px-6 py-7 sm:px-8 md:grid-cols-[1fr_auto]">
                        <div className="min-w-0">
                            <Badge variant={statusVariants[registration.status] ?? 'neutral'}>
                                {humanize(registration.status)}
                            </Badge>
                            <h1 className="mt-3 text-2xl font-semibold leading-snug">{event?.title ?? 'PAAN event'}</h1>

                            <dl className="mt-5 space-y-3 text-sm">
                                <div className="flex items-start gap-3">
                                    <CalendarDays className="mt-0.5 size-4 shrink-0 text-primary" />
                                    <div>
                                        <dt className="text-muted-foreground">Date and time</dt>
                                        <dd className="font-medium">
                                            {formatDateTime(event?.starts_at)}
                                            {event?.timezone ? ` (${event.timezone})` : ''}
                                        </dd>
                                    </div>
                                </div>
                                <div className="flex items-start gap-3">
                                    {event?.is_online ? (
                                        <Globe2 className="mt-0.5 size-4 shrink-0 text-primary" />
                                    ) : (
                                        <MapPin className="mt-0.5 size-4 shrink-0 text-primary" />
                                    )}
                                    <div>
                                        <dt className="text-muted-foreground">
                                            {event?.is_online ? 'Online' : 'Venue'}
                                        </dt>
                                        <dd className="font-medium">
                                            {event?.is_online
                                                ? 'Joining details will be emailed'
                                                : event?.venue || 'To be announced'}
                                        </dd>
                                    </div>
                                </div>
                                <div className="flex items-start gap-3">
                                    <Ticket className="mt-0.5 size-4 shrink-0 text-primary" />
                                    <div>
                                        <dt className="text-muted-foreground">Ticket</dt>
                                        <dd className="font-medium">
                                            {registration.ticket_type?.name ?? 'General admission'}
                                        </dd>
                                    </div>
                                </div>
                            </dl>
                        </div>

                        <div className="flex flex-col items-center justify-center gap-3 justify-self-center rounded-xl border border-border bg-white p-4 text-slate-900">
                            <QRCodeSVG value={registration.qr_token} size={172} level="M" />
                            <p className="flex items-center gap-1.5 text-[11px] font-medium text-slate-600">
                                <QrCode className="size-3.5" /> Scan at the entrance
                            </p>
                            <p className="font-mono text-[10px] uppercase tracking-wider text-slate-500">
                                Pass {registration.id.slice(0, 8)}
                            </p>
                        </div>
                    </div>

                    <footer className="border-t border-border bg-muted/40 px-6 py-4 sm:px-8">
                        <div className="flex flex-wrap items-end justify-between gap-4">
                            <div>
                                <p className="text-[11px] uppercase tracking-wide text-muted-foreground">Pass holder</p>
                                <p className="mt-0.5 font-medium">{member.name}</p>
                                <p className="text-xs text-muted-foreground">
                                    {member.member_number ? `Member no. ${member.member_number}` : member.email}
                                </p>
                            </div>
                            <p className="max-w-xs text-[11px] leading-relaxed text-muted-foreground">
                                This pass is personal and valid for one attendee. Present the QR code at check-in.
                            </p>
                        </div>
                    </footer>
                </article>

                <p className="mt-4 text-center text-xs text-muted-foreground print:hidden">
                    Tip: choose “Save as PDF” in the print dialog to download a copy of your pass.
                </p>
            </div>
        </div>
    );
}
