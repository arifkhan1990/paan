import { Head, Link } from '@inertiajs/react';
import { ArrowUpRight, Globe2, MapPin, Users } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Badge from '../../components/ui/Badge';
import { buttonStyles } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/PageHeader';
import { humanize } from '../../lib/utils';

interface Chapter {
    id: string;
    name: string;
    slug: string;
    type: string;
    country: string;
    city?: string | null;
    description?: string | null;
    members: number;
}

interface Props {
    chapters?: Chapter[] | null;
}

export default function Chapters({ chapters }: Props) {
    const items = chapters ?? [];

    return (
        <PublicLayout>
            <Head title="Global chapters · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Chapters</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">
                        A network without borders
                    </h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        Country and city chapters connect alumni where they live and work — from Dhaka to London,
                        Toronto, Dubai, and beyond.
                    </p>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                {items.length === 0 ? (
                    <EmptyState
                        icon={<Globe2 />}
                        title="No active chapters yet"
                        description="Chapters appear here once the association approves their charter."
                        action={
                            <Link href="/contact" className={buttonStyles({ variant: 'outline' })}>
                                Start a chapter
                            </Link>
                        }
                    />
                ) : (
                    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                        {items.map((chapter) => (
                            <article
                                key={chapter.id}
                                className="flex flex-col rounded-xl border border-border bg-card p-6 shadow-xs"
                            >
                                <div className="flex items-center justify-between gap-3">
                                    <span className="grid size-10 place-items-center rounded-lg bg-primary-muted text-primary">
                                        <Globe2 className="size-5" />
                                    </span>
                                    <Badge variant="outline">{humanize(chapter.type)}</Badge>
                                </div>

                                <h2 className="mt-4 text-lg font-semibold">
                                    <Link href={`/chapters/${chapter.slug}`} className="hover:text-primary">
                                        {chapter.name}
                                    </Link>
                                </h2>

                                <p className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                                    <MapPin className="size-3.5" />
                                    {[chapter.city, chapter.country].filter(Boolean).join(', ')}
                                </p>

                                <p className="mt-3 line-clamp-3 flex-1 text-sm leading-relaxed text-muted-foreground">
                                    {chapter.description || 'A local community for Primeasia graduates.'}
                                </p>

                                <div className="mt-5 flex items-center justify-between border-t border-border pt-4">
                                    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                                        <Users className="size-3.5" /> {chapter.members} members
                                    </span>
                                    <Link
                                        href={`/chapters/${chapter.slug}`}
                                        className="inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
                                    >
                                        Visit <ArrowUpRight className="size-3.5" />
                                    </Link>
                                </div>
                            </article>
                        ))}
                    </div>
                )}
            </section>
        </PublicLayout>
    );
}
