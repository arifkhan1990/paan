import { Link } from '@inertiajs/react';
import { Activity, BadgeCheck, Clock3, ShieldCheck, UserRound, Users } from 'lucide-react';

import AppLayout from '../../components/AppLayout';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import PageHeader from '../../components/ui/PageHeader';
import { StatCard } from '../../components/ui/Progress';
import { humanize, relativeTime } from '../../lib/utils';

interface AuditLog {
    id: string;
    action: string;
    entity_type: string;
    created_at: string;
}

interface Props {
    statistics: {
        users: number;
        active_memberships: number;
        pending_verifications: number;
        public_profiles: number;
    };
    audit_logs: AuditLog[] | null;
}

const modules = ['Verification', 'Membership', 'Finance', 'Events', 'Governance', 'CMS', 'Reports', 'Recruitment'];

export default function AdminOverview({ statistics, audit_logs }: Props) {
    const logs = audit_logs ?? [];

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Administration"
                title="Association management"
                description="Operational health of the platform: membership, verification, and audit activity."
                actions={
                    <Badge variant="success">
                        <ShieldCheck className="size-3" /> Restricted access
                    </Badge>
                }
            />

            <div className="mt-7 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <StatCard
                    label="Registered users"
                    value={statistics.users}
                    hint="All accounts on the platform"
                    icon={<Users />}
                />
                <StatCard
                    label="Active memberships"
                    value={statistics.active_memberships}
                    hint="Currently valid members"
                    icon={<BadgeCheck />}
                />
                <StatCard
                    label="Pending verifications"
                    value={statistics.pending_verifications}
                    hint="Awaiting review"
                    icon={<Clock3 />}
                />
                <StatCard
                    label="Public profiles"
                    value={statistics.public_profiles}
                    hint="Listed in the directory"
                    icon={<UserRound />}
                />
            </div>

            <div className="mt-6 grid items-start gap-6 lg:grid-cols-3">
                <Card className="lg:col-span-2">
                    <CardHeader className="flex-row items-center justify-between gap-3">
                        <div>
                            <CardTitle>Recent administrative activity</CardTitle>
                            <p className="mt-1 text-sm text-muted-foreground">
                                Every privileged action is written to the audit trail.
                            </p>
                        </div>
                        <Link href="/admin/audit-logs" className={buttonStyles({ variant: 'outline', size: 'sm' })}>
                            <Activity /> View audit trail
                        </Link>
                    </CardHeader>
                    <CardContent>
                        {logs.length > 0 ? (
                            <div className="overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead>
                                        <tr className="border-b border-border text-xs uppercase tracking-wide text-muted-foreground">
                                            <th className="pb-2 font-medium">Action</th>
                                            <th className="pb-2 font-medium">Entity</th>
                                            <th className="pb-2 text-right font-medium">When</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-border">
                                        {logs.map((entry) => (
                                            <tr key={entry.id}>
                                                <td className="py-3 pr-4 font-medium">{humanize(entry.action)}</td>
                                                <td className="py-3 pr-4">
                                                    <span className="rounded-md bg-muted px-2 py-0.5 text-xs text-muted-foreground">
                                                        {humanize(entry.entity_type)}
                                                    </span>
                                                </td>
                                                <td className="whitespace-nowrap py-3 text-right text-xs text-muted-foreground">
                                                    {relativeTime(entry.created_at)}
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        ) : (
                            <p className="rounded-lg border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
                                No administrative actions recorded yet.
                            </p>
                        )}
                    </CardContent>
                </Card>

                <div className="space-y-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>Workflow coverage</CardTitle>
                            <p className="text-sm text-muted-foreground">Managed through the versioned API.</p>
                        </CardHeader>
                        <CardContent>
                            <div className="flex flex-wrap gap-1.5">
                                {modules.map((module) => (
                                    <span
                                        key={module}
                                        className="rounded-md border border-border bg-muted/50 px-2.5 py-1 text-xs font-medium text-foreground/80"
                                    >
                                        {module}
                                    </span>
                                ))}
                            </div>
                            <p className="mt-4 border-t border-border pt-4 text-xs leading-relaxed text-muted-foreground">
                                All administrative endpoints are versioned under{' '}
                                <code className="rounded bg-muted px-1 py-0.5 text-[11px] text-foreground/80">
                                    /api/v1
                                </code>
                                .
                            </p>
                        </CardContent>
                    </Card>

                    <Card className="bg-sidebar text-sidebar-foreground">
                        <CardContent className="p-6 pt-6">
                            <span className="grid size-9 place-items-center rounded-lg bg-white/10">
                                <ShieldCheck className="size-4" />
                            </span>
                            <p className="mt-4 font-medium">Maker-checker enforced</p>
                            <p className="mt-1.5 text-sm leading-relaxed text-white/60">
                                Journals, deletions, and high-impact records require a second authorised approver.
                            </p>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
