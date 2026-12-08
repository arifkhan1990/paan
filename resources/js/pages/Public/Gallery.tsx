import { Head } from '@inertiajs/react';
import { ImageIcon } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import { EmptyState } from '../../components/ui/PageHeader';
import { formatDate } from '../../lib/utils';

interface Image {
    id: string;
    name: string;
    url: string;
    created_at?: string | null;
}

interface Props {
    images?: Image[] | null;
}

export default function Gallery({ images }: Props) {
    const items = images ?? [];

    return (
        <PublicLayout>
            <Head title="Gallery · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Gallery</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">
                        Moments from the community
                    </h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        Reunions, seminars, chapter meetups, and campus memories shared by the association.
                    </p>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                {items.length === 0 ? (
                    <EmptyState
                        icon={<ImageIcon />}
                        title="No photos published yet"
                        description="Event and reunion albums will appear here once the content team publishes them."
                    />
                ) : (
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {items.map((image) => (
                            <figure
                                key={image.id}
                                className="group overflow-hidden rounded-xl border border-border bg-card shadow-xs"
                            >
                                <div className="aspect-[4/3] overflow-hidden bg-muted">
                                    <img
                                        src={image.url}
                                        alt={image.name}
                                        loading="lazy"
                                        className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
                                    />
                                </div>
                                <figcaption className="flex items-center justify-between gap-3 p-4 text-xs text-muted-foreground">
                                    <span className="truncate">{image.name}</span>
                                    <span className="shrink-0">{formatDate(image.created_at)}</span>
                                </figcaption>
                            </figure>
                        ))}
                    </div>
                )}
            </section>
        </PublicLayout>
    );
}
