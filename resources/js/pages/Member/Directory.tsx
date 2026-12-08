import { Link } from '@inertiajs/react';
import { Briefcase, MapPin, Search, Sparkles, Users } from 'lucide-react';
import { useMemo, useState } from 'react';

import AppLayout from '../../components/AppLayout';
import Avatar from '../../components/ui/Avatar';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/PageHeader';
import { Input } from '../../components/ui/Input';
import PageHeader from '../../components/ui/PageHeader';
import { cn } from '../../lib/utils';

interface Employment {
    company: string;
    title: string;
    is_current?: boolean;
}

interface Skill {
    id: string;
    name: string;
}

interface Profile {
    id: string;
    headline?: string | null;
    country?: string | null;
    city?: string | null;
    industry?: string | null;
    current_company?: string | null;
    job_title?: string | null;
    featured?: boolean;
    name?: string | null;
    employments?: Employment[] | null;
    skills?: Skill[] | null;
}

interface Props {
    profiles: Profile[] | null;
}

export default function Directory({ profiles }: Props) {
    const [query, setQuery] = useState('');
    const [industry, setIndustry] = useState('All');
    const all = profiles ?? [];

    const industries = useMemo(() => {
        const found = new Set(all.map((profile) => profile.industry).filter(Boolean) as string[]);
        return ['All', ...Array.from(found).sort().slice(0, 6)];
    }, [all]);

    const visible = useMemo(() => {
        const term = query.trim().toLowerCase();

        return all.filter((profile) => {
            if (industry !== 'All' && profile.industry !== industry) return false;
            if (!term) return true;

            const haystack = [
                profile.name,
                profile.headline,
                profile.job_title,
                profile.current_company,
                profile.industry,
                profile.city,
                profile.country,
                ...(profile.skills ?? []).map((skill) => skill.name),
                ...(profile.employments ?? []).map((employment) => `${employment.title} ${employment.company}`),
            ]
                .filter(Boolean)
                .join(' ')
                .toLowerCase();

            return haystack.includes(term);
        });
    }, [all, industry, query]);

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Network"
                title="Alumni directory"
                description="Verified graduates who chose to be listed. Private profiles and personal contact details never appear here."
                actions={
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 text-xs text-muted-foreground shadow-xs">
                        <Users className="size-3.5" /> {all.length} listed alumni
                    </span>
                }
            />

            <div className="mt-7 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div className="relative w-full lg:max-w-sm">
                    <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                    <Input
                        type="search"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search by name, company, city, or skill…"
                        className="pl-9"
                        aria-label="Search alumni"
                    />
                </div>

                <div className="flex flex-wrap gap-1.5">
                    {industries.map((item) => (
                        <button
                            key={item}
                            type="button"
                            onClick={() => setIndustry(item)}
                            className={cn(
                                'rounded-full border px-3 py-1 text-xs font-medium transition-colors',
                                industry === item
                                    ? 'border-primary bg-primary text-primary-foreground'
                                    : 'border-border bg-card text-muted-foreground hover:bg-muted hover:text-foreground',
                            )}
                        >
                            {item}
                        </button>
                    ))}
                </div>
            </div>

            {visible.length > 0 ? (
                <>
                    <div className="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                        {visible.map((profile) => {
                            const current = (profile.employments ?? []).find((employment) => employment.is_current);
                            const role = current?.title || profile.job_title;
                            const company = current?.company || profile.current_company;
                            const location = [profile.city, profile.country].filter(Boolean).join(', ');

                            return (
                                <article
                                    key={profile.id}
                                    className="group flex flex-col rounded-xl border border-border bg-card p-5 shadow-xs transition-all hover:border-primary/30 hover:shadow-md"
                                >
                                    <div className="flex items-start justify-between gap-3">
                                        <div className="flex items-center gap-3">
                                            <Avatar name={profile.name} size="lg" />
                                            <div className="min-w-0">
                                                <h2 className="truncate font-semibold">{profile.name ?? 'Alumnus'}</h2>
                                                <p className="line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                                                    {profile.headline || 'Primeasia alumnus'}
                                                </p>
                                            </div>
                                        </div>
                                        {profile.featured && (
                                            <Badge variant="warning">
                                                <Sparkles className="size-3" /> Featured
                                            </Badge>
                                        )}
                                    </div>

                                    <dl className="mt-4 space-y-1.5 text-sm">
                                        {(role || company) && (
                                            <div className="flex items-center gap-2 text-foreground/90">
                                                <Briefcase className="size-3.5 shrink-0 text-muted-foreground" />
                                                <span className="truncate">
                                                    {[role, company].filter(Boolean).join(' · ')}
                                                </span>
                                            </div>
                                        )}
                                        {location && (
                                            <div className="flex items-center gap-2 text-muted-foreground">
                                                <MapPin className="size-3.5 shrink-0" />
                                                <span className="truncate">{location}</span>
                                            </div>
                                        )}
                                    </dl>

                                    {(profile.skills ?? []).length > 0 && (
                                        <div className="mt-4 flex flex-wrap gap-1.5">
                                            {(profile.skills ?? []).slice(0, 3).map((skill) => (
                                                <span
                                                    key={skill.id}
                                                    className="rounded-md bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground"
                                                >
                                                    {skill.name}
                                                </span>
                                            ))}
                                            {(profile.skills ?? []).length > 3 && (
                                                <span className="px-1 py-0.5 text-[11px] text-muted-foreground">
                                                    +{(profile.skills ?? []).length - 3}
                                                </span>
                                            )}
                                        </div>
                                    )}

                                    <div className="mt-auto flex items-center justify-between gap-2 border-t border-border pt-4">
                                        <span className="truncate text-xs text-muted-foreground">
                                            {profile.industry || 'Primeasia graduate'}
                                        </span>
                                        <Link
                                            href="/profile"
                                            className={buttonStyles({
                                                variant: 'ghost',
                                                size: 'sm',
                                                className: '-mr-1',
                                            })}
                                        >
                                            View profile
                                        </Link>
                                    </div>
                                </article>
                            );
                        })}
                    </div>

                    <p className="mt-6 text-center text-xs text-muted-foreground">
                        Showing {visible.length} of {all.length} listed alumni
                    </p>
                </>
            ) : (
                <EmptyState
                    className="mt-6"
                    icon={<Users />}
                    title={all.length === 0 ? 'No alumni are listed yet' : 'No alumni match your search'}
                    description={
                        all.length === 0
                            ? 'Verified graduates appear here once they make their profile visible.'
                            : 'Try a different name, company, city, or skill.'
                    }
                    action={
                        all.length > 0 ? (
                            <button
                                type="button"
                                onClick={() => {
                                    setQuery('');
                                    setIndustry('All');
                                }}
                                className={buttonStyles({ variant: 'outline', size: 'sm' })}
                            >
                                Clear filters
                            </button>
                        ) : undefined
                    }
                />
            )}
        </AppLayout>
    );
}
