import { Head } from '@inertiajs/react';
import { Building2, MapPin, Search, Users } from 'lucide-react';
import { useMemo, useState } from 'react';

import PublicLayout from '../../components/PublicLayout';
import Avatar from '../../components/ui/Avatar';
import { buttonStyles } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import { EmptyState } from '../../components/ui/PageHeader';

interface Profile {
    id: string;
    name?: string | null;
    headline?: string | null;
    photo_path?: string | null;
    country?: string | null;
    city?: string | null;
    industry?: string | null;
    current_company?: string | null;
    job_title?: string | null;
    featured?: boolean;
    skills?: { id: string; name: string }[] | null;
}

interface Props {
    profiles?: Profile[] | null;
}

export default function Alumni({ profiles }: Props) {
    const [query, setQuery] = useState('');
    const all = profiles ?? [];

    const visible = useMemo(() => {
        const term = query.trim().toLowerCase();
        if (!term) return all;

        return all.filter((profile) =>
            [
                profile.name,
                profile.headline,
                profile.job_title,
                profile.current_company,
                profile.industry,
                profile.city,
                profile.country,
                ...(profile.skills ?? []).map((skill) => skill.name),
            ]
                .filter(Boolean)
                .join(' ')
                .toLowerCase()
                .includes(term),
        );
    }, [all, query]);

    return (
        <PublicLayout>
            <Head title="Alumni directory · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Public directory</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">Meet the alumni</h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        A preview of graduates who chose to publish a professional profile. Contact details and private
                        fields are never shown publicly.
                    </p>

                    <div className="mt-8 flex flex-wrap items-center gap-3">
                        <div className="relative w-full max-w-sm">
                            <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                            <Input
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                placeholder="Search by name, company, city, or skill"
                                className="pl-9"
                                aria-label="Search alumni"
                            />
                        </div>
                        <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                            <Users className="size-3.5" /> {all.length} public{' '}
                            {all.length === 1 ? 'profile' : 'profiles'}
                        </span>
                    </div>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                {visible.length === 0 ? (
                    <EmptyState
                        title={all.length === 0 ? 'No public profiles yet' : 'No matches'}
                        description={
                            all.length === 0
                                ? 'Alumni who opt in to the public directory will appear here.'
                                : 'Try a different name, company, city, or skill.'
                        }
                        action={
                            <a href="/register" className={buttonStyles()}>
                                Join the network
                            </a>
                        }
                    />
                ) : (
                    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                        {visible.map((profile) => {
                            const location = [profile.city, profile.country].filter(Boolean).join(', ');

                            return (
                                <article
                                    key={profile.id}
                                    className="rounded-xl border border-border bg-card p-6 shadow-xs"
                                >
                                    <div className="flex items-center gap-3">
                                        <Avatar name={profile.name} size="lg" />
                                        <div className="min-w-0">
                                            <h2 className="truncate font-semibold">
                                                {profile.name ?? 'Primeasia alumnus'}
                                            </h2>
                                            <p className="line-clamp-1 text-xs text-muted-foreground">
                                                {profile.headline || 'Primeasia graduate'}
                                            </p>
                                        </div>
                                    </div>

                                    <div className="mt-5 space-y-2 text-sm text-muted-foreground">
                                        {(profile.job_title || profile.current_company) && (
                                            <p className="flex items-start gap-2">
                                                <Building2 className="mt-0.5 size-3.5 shrink-0" />
                                                <span className="line-clamp-2">
                                                    {[profile.job_title, profile.current_company]
                                                        .filter(Boolean)
                                                        .join(' · ')}
                                                </span>
                                            </p>
                                        )}
                                        {location && (
                                            <p className="flex items-center gap-2">
                                                <MapPin className="size-3.5 shrink-0" /> {location}
                                            </p>
                                        )}
                                    </div>

                                    {(profile.skills?.length ?? 0) > 0 && (
                                        <div className="mt-4 flex flex-wrap gap-1.5">
                                            {profile.skills?.slice(0, 4).map((skill) => (
                                                <span
                                                    key={skill.id}
                                                    className="rounded-full bg-muted px-2 py-0.5 text-[11px] text-muted-foreground"
                                                >
                                                    {skill.name}
                                                </span>
                                            ))}
                                        </div>
                                    )}
                                </article>
                            );
                        })}
                    </div>
                )}

                <div className="mt-12 rounded-xl border border-border bg-muted/40 p-6 sm:flex sm:items-center sm:justify-between sm:gap-6">
                    <div>
                        <p className="font-medium">Looking for the full directory?</p>
                        <p className="mt-1 text-sm text-muted-foreground">
                            Verified members can search by batch, department, country, and industry inside the portal.
                        </p>
                    </div>
                    <a href="/login" className={buttonStyles({ className: 'mt-4 sm:mt-0' })}>
                        Member sign in
                    </a>
                </div>
            </section>
        </PublicLayout>
    );
}
