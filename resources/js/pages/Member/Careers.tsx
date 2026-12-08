import { Briefcase, Building2, Clock, MapPin, Search, Wifi } from 'lucide-react';
import { useMemo, useState } from 'react';

import AppLayout from '../../components/AppLayout';
import Badge from '../../components/ui/Badge';
import { Input } from '../../components/ui/Input';
import PageHeader, { EmptyState } from '../../components/ui/PageHeader';
import { humanize, initials, relativeTime } from '../../lib/utils';

interface Company {
    name: string;
}

interface Job {
    id: string;
    title: string;
    description: string;
    employment_type: string;
    location?: string | null;
    is_remote?: boolean;
    company?: Company | null;
    published_at?: string | null;
}

interface Props {
    jobs: Job[] | null;
}

export default function Careers({ jobs }: Props) {
    const all = jobs ?? [];
    const [query, setQuery] = useState('');

    const visible = useMemo(() => {
        const term = query.trim().toLowerCase();
        if (!term) return all;

        return all.filter((job) =>
            [job.title, job.company?.name, job.location, job.employment_type, job.description]
                .filter(Boolean)
                .join(' ')
                .toLowerCase()
                .includes(term),
        );
    }, [all, query]);

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Programmes"
                title="Career opportunities"
                description="Roles shared by alumni employers and association partners — from internships to leadership."
                actions={
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 text-xs text-muted-foreground shadow-xs">
                        <Briefcase className="size-3.5" /> {all.length} open roles
                    </span>
                }
            />

            <div className="relative mt-7 max-w-sm">
                <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                    type="search"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder="Search role, company, or location…"
                    className="pl-9"
                    aria-label="Search jobs"
                />
            </div>

            <div className="mt-5 space-y-3">
                {visible.map((job) => (
                    <article
                        key={job.id}
                        className="rounded-xl border border-border bg-card p-5 shadow-xs transition-colors hover:border-primary/30 sm:p-6"
                    >
                        <div className="flex flex-wrap items-start gap-4">
                            <span className="grid size-12 shrink-0 place-items-center rounded-xl border border-border bg-muted/50 text-sm font-semibold text-muted-foreground">
                                {initials(job.company?.name ?? job.title)}
                            </span>

                            <div className="min-w-0 flex-1">
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <div>
                                        <h2 className="text-lg font-semibold tracking-tight">{job.title}</h2>
                                        <p className="mt-0.5 flex items-center gap-1.5 text-sm text-muted-foreground">
                                            <Building2 className="size-3.5" />
                                            {job.company?.name || 'Alumni company'}
                                        </p>
                                    </div>
                                    <Badge variant="brand">{humanize(job.employment_type)}</Badge>
                                </div>

                                <p className="mt-3 line-clamp-2 text-sm leading-relaxed text-muted-foreground">
                                    {job.description}
                                </p>

                                <div className="mt-4 flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-border pt-3 text-xs text-muted-foreground">
                                    <span className="inline-flex items-center gap-1.5">
                                        {job.is_remote ? (
                                            <Wifi className="size-3.5" />
                                        ) : (
                                            <MapPin className="size-3.5" />
                                        )}
                                        {job.is_remote ? 'Remote' : job.location || 'Location not stated'}
                                    </span>
                                    {job.published_at && (
                                        <span className="inline-flex items-center gap-1.5">
                                            <Clock className="size-3.5" /> Posted {relativeTime(job.published_at)}
                                        </span>
                                    )}
                                </div>
                            </div>
                        </div>
                    </article>
                ))}
            </div>

            {visible.length === 0 && (
                <EmptyState
                    className="mt-5"
                    icon={<Briefcase />}
                    title={all.length === 0 ? 'No vacancies published yet' : 'No roles match your search'}
                    description={
                        all.length === 0
                            ? 'New alumni-shared opportunities will appear here as they are posted.'
                            : 'Try a different role, company, or location.'
                    }
                />
            )}
        </AppLayout>
    );
}
