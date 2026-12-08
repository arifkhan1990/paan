import { Globe2, MapPin, Users } from 'lucide-react';

import AppLayout from '../../components/AppLayout';
import Badge from '../../components/ui/Badge';
import PageHeader, { EmptyState } from '../../components/ui/PageHeader';
import { humanize } from '../../lib/utils';

interface Chapter {
    id: string;
    name: string;
    type: string;
    country: string;
    city?: string | null;
    description?: string | null;
}

interface Props {
    chapters: Chapter[] | null;
}

export default function Chapters({ chapters }: Props) {
    const all = chapters ?? [];
    const countries = new Set(all.map((chapter) => chapter.country)).size;

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Network"
                title="Global chapters"
                description="Local alumni communities that host meetups, mentorship circles, and service projects around the world."
                actions={
                    <div className="flex items-center gap-2 text-xs text-muted-foreground">
                        <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 shadow-xs">
                            <Globe2 className="size-3.5" /> {countries} countries
                        </span>
                        <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 shadow-xs">
                            <Users className="size-3.5" /> {all.length} chapters
                        </span>
                    </div>
                }
            />

            <div className="mt-7 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                {all.map((chapter) => (
                    <article
                        key={chapter.id}
                        className="flex flex-col rounded-xl border border-border bg-card p-5 shadow-xs transition-colors hover:border-primary/30"
                    >
                        <div className="flex items-start justify-between gap-3">
                            <span className="grid size-10 place-items-center rounded-lg bg-primary-muted text-primary">
                                <Globe2 className="size-5" />
                            </span>
                            <Badge variant="neutral">{humanize(chapter.type)}</Badge>
                        </div>

                        <h2 className="mt-4 font-semibold tracking-tight">{chapter.name}</h2>
                        <p className="mt-1 flex items-center gap-1.5 text-sm text-muted-foreground">
                            <MapPin className="size-3.5" />
                            {[chapter.city, chapter.country].filter(Boolean).join(', ')}
                        </p>

                        {chapter.description && (
                            <p className="mt-3 line-clamp-3 text-sm leading-relaxed text-muted-foreground">
                                {chapter.description}
                            </p>
                        )}

                        <p className="mt-auto pt-4 text-xs font-medium text-primary">Chapter community</p>
                    </article>
                ))}
            </div>

            {all.length === 0 && (
                <EmptyState
                    className="mt-7"
                    icon={<Globe2 />}
                    title="No chapters are active yet"
                    description="Chapters launch as local alumni communities formalise. Check back soon."
                />
            )}
        </AppLayout>
    );
}
