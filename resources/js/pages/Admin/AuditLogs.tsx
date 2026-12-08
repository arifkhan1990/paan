import { Head, Link, router } from '@inertiajs/react';
import { Download, Filter, RotateCcw, ShieldCheck } from 'lucide-react';
import { useState } from 'react';

import AppLayout from '../../components/AppLayout';
import Badge from '../../components/ui/Badge';
import Button, { buttonStyles } from '../../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import { Field, Input } from '../../components/ui/Input';
import PageHeader from '../../components/ui/PageHeader';
import { formatDateTime, humanize } from '../../lib/utils';

interface Entry {
    id: string;
    action: string;
    entity_type: string;
    entity_id?: string | null;
    ip_address?: string | null;
    created_at: string;
    actor?: { id: number; name: string; email: string } | null;
}

interface Props {
    logs: {
        data?: Entry[] | null;
        total?: number;
        current_page?: number;
        last_page?: number;
        prev_page_url?: string | null;
        next_page_url?: string | null;
    };
    filters: {
        actor?: string;
        entity_type?: string;
        action?: string;
        from?: string;
        to?: string;
    };
}

export default function AuditLogs({ logs, filters }: Props) {
    const [form, setForm] = useState({
        actor: filters.actor ?? '',
        entity_type: filters.entity_type ?? '',
        action: filters.action ?? '',
        from: filters.from ?? '',
        to: filters.to ?? '',
    });

    const entries = logs.data ?? [];
    const exportQuery = new URLSearchParams(
        Object.entries(form).filter(([, value]) => value !== '') as [string, string][],
    ).toString();

    function apply(event: React.FormEvent) {
        event.preventDefault();
        router.get('/admin/audit-logs', form, { preserveState: true, preserveScroll: true });
    }

    function clear() {
        const empty = { actor: '', entity_type: '', action: '', from: '', to: '' };
        setForm(empty);
        router.get('/admin/audit-logs', {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout>
            <Head title="Audit trail · PAAN" />

            <PageHeader
                eyebrow="Administration"
                title="Audit trail"
                description="Every privileged mutation and refusal, with actor and timestamp. Records are append-only."
                actions={
                    <>
                        <a
                            href={`/api/v1/admin/audit-logs/export${exportQuery ? `?${exportQuery}` : ''}`}
                            className={buttonStyles({ variant: 'outline', size: 'sm' })}
                        >
                            <Download /> Export CSV
                        </a>
                        <Badge variant="success">
                            <ShieldCheck className="size-3" /> Restricted access
                        </Badge>
                    </>
                }
            />

            <Card className="mt-7">
                <CardHeader>
                    <CardTitle className="flex items-center gap-2">
                        <Filter className="size-4 text-primary" /> Filters
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <form className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5" onSubmit={apply}>
                        <Field label="Actor" htmlFor="actor" hint="Name, email, or ID">
                            <Input
                                id="actor"
                                value={form.actor}
                                onChange={(event) => setForm({ ...form, actor: event.target.value })}
                                placeholder="e.g. 42 or Ayesha"
                            />
                        </Field>

                        <Field label="Entity type" htmlFor="entity_type">
                            <Input
                                id="entity_type"
                                value={form.entity_type}
                                onChange={(event) => setForm({ ...form, entity_type: event.target.value })}
                                placeholder="user, journal, event"
                            />
                        </Field>

                        <Field label="Action" htmlFor="action">
                            <Input
                                id="action"
                                value={form.action}
                                onChange={(event) => setForm({ ...form, action: event.target.value })}
                                placeholder="admin.users.suspend"
                            />
                        </Field>

                        <Field label="From" htmlFor="from">
                            <Input
                                id="from"
                                type="date"
                                value={form.from}
                                onChange={(event) => setForm({ ...form, from: event.target.value })}
                            />
                        </Field>

                        <Field label="To" htmlFor="to">
                            <Input
                                id="to"
                                type="date"
                                value={form.to}
                                onChange={(event) => setForm({ ...form, to: event.target.value })}
                            />
                        </Field>

                        <div className="flex flex-wrap items-center gap-2 sm:col-span-2 lg:col-span-5">
                            <Button type="submit" size="sm">
                                Apply filters
                            </Button>
                            <Button type="button" variant="outline" size="sm" onClick={clear}>
                                <RotateCcw /> Clear
                            </Button>
                            <span className="ml-auto text-xs text-muted-foreground">
                                {logs.total ?? entries.length} {logs.total === 1 ? 'entry' : 'entries'}
                            </span>
                        </div>
                    </form>
                </CardContent>
            </Card>

            <Card className="mt-6">
                <CardContent className="p-0">
                    {entries.length === 0 ? (
                        <p className="p-10 text-center text-sm text-muted-foreground">
                            No audit entries match these filters.
                        </p>
                    ) : (
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[760px] text-left text-sm">
                                <thead>
                                    <tr className="border-b border-border text-xs uppercase tracking-wide text-muted-foreground">
                                        <th className="px-5 py-3 font-medium">When</th>
                                        <th className="px-5 py-3 font-medium">Actor</th>
                                        <th className="px-5 py-3 font-medium">Action</th>
                                        <th className="px-5 py-3 font-medium">Target</th>
                                        <th className="px-5 py-3 font-medium">IP</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-border">
                                    {entries.map((entry) => (
                                        <tr key={entry.id}>
                                            <td className="whitespace-nowrap px-5 py-3 text-xs text-muted-foreground">
                                                {formatDateTime(entry.created_at)}
                                            </td>
                                            <td className="px-5 py-3">
                                                {entry.actor ? (
                                                    <div>
                                                        <p className="font-medium">{entry.actor.name}</p>
                                                        <p className="text-xs text-muted-foreground">
                                                            {entry.actor.email}
                                                        </p>
                                                    </div>
                                                ) : (
                                                    <span className="text-xs text-muted-foreground">
                                                        System / anonymous
                                                    </span>
                                                )}
                                            </td>
                                            <td className="px-5 py-3 font-medium">{humanize(entry.action)}</td>
                                            <td className="px-5 py-3">
                                                <span className="rounded-md bg-muted px-2 py-0.5 text-xs text-muted-foreground">
                                                    {humanize(entry.entity_type)}
                                                </span>
                                                {entry.entity_id && (
                                                    <p className="mt-1 max-w-56 truncate text-xs text-muted-foreground">
                                                        {entry.entity_id}
                                                    </p>
                                                )}
                                            </td>
                                            <td className="whitespace-nowrap px-5 py-3 text-xs text-muted-foreground">
                                                {entry.ip_address || '—'}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </CardContent>
            </Card>

            {(logs.last_page ?? 1) > 1 && (
                <nav className="mt-6 flex items-center justify-between gap-4" aria-label="Audit log pagination">
                    {logs.prev_page_url ? (
                        <Link href={logs.prev_page_url} className="text-sm font-medium text-primary hover:underline">
                            Newer entries
                        </Link>
                    ) : (
                        <span />
                    )}
                    <span className="text-xs text-muted-foreground">
                        Page {logs.current_page} of {logs.last_page}
                    </span>
                    {logs.next_page_url ? (
                        <Link href={logs.next_page_url} className="text-sm font-medium text-primary hover:underline">
                            Older entries
                        </Link>
                    ) : (
                        <span />
                    )}
                </nav>
            )}
        </AppLayout>
    );
}
