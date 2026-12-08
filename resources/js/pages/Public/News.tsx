import { Head, Link } from '@inertiajs/react';
import { ArrowUpRight, CalendarDays } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import { buttonStyles } from '../../components/ui/Button';
import { EmptyState } from '../../components/ui/PageHeader';
import { formatDate } from '../../lib/utils';

interface Article {
    id: string;
    title: string;
    slug: string;
    excerpt?: string | null;
    category?: string | null;
    published_at?: string | null;
}

interface Props {
    articles?: {
        data?: Article[] | null;
        total?: number;
        current_page?: number;
        last_page?: number;
        prev_page_url?: string | null;
        next_page_url?: string | null;
    } | null;
}

export default function News({ articles }: Props) {
    const items = articles?.data ?? [];
    const total = articles?.total ?? items.length;
    const currentPage = articles?.current_page ?? 1;
    const lastPage = articles?.last_page ?? 1;

    return (
        <PublicLayout>
            <Head title="News & announcements · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Newsroom</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">News &amp; announcements</h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        Official notices, association updates, minutes, and stories from the CSE &amp; CSIT community.
                    </p>
                    <p className="mt-2 text-xs text-muted-foreground">
                        {total} published {total === 1 ? 'item' : 'items'}
                    </p>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                {items.length === 0 ? (
                    <EmptyState
                        title="No news yet"
                        description="Published news and announcements from the association will appear here."
                    />
                ) : (
                    <div className="grid gap-5 md:grid-cols-2 lg:grid-cols-3">
                        {items.map((article) => (
                            <article
                                key={article.id}
                                className="flex flex-col rounded-xl border border-border bg-card p-6 shadow-xs transition-colors hover:border-primary/30"
                            >
                                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                                    <CalendarDays className="size-3.5" />
                                    {formatDate(article.published_at)}
                                    {article.category && (
                                        <span className="rounded-full bg-muted px-2 py-0.5">{article.category}</span>
                                    )}
                                </div>

                                <h2 className="mt-4 text-lg font-semibold leading-snug">
                                    <Link href={`/news/${article.slug}`} className="hover:text-primary">
                                        {article.title}
                                    </Link>
                                </h2>

                                {article.excerpt && (
                                    <p className="mt-2 line-clamp-3 text-sm leading-relaxed text-muted-foreground">
                                        {article.excerpt}
                                    </p>
                                )}

                                <Link
                                    href={`/news/${article.slug}`}
                                    className="mt-5 inline-flex items-center gap-1 text-sm font-medium text-primary hover:underline"
                                >
                                    Read more <ArrowUpRight className="size-3.5" />
                                </Link>
                            </article>
                        ))}
                    </div>
                )}

                {lastPage > 1 && (
                    <nav className="mt-10 flex items-center justify-between gap-4" aria-label="News pagination">
                        {articles?.prev_page_url ? (
                            <Link
                                href={articles.prev_page_url}
                                className={buttonStyles({ variant: 'outline', size: 'sm' })}
                            >
                                Newer stories
                            </Link>
                        ) : (
                            <span />
                        )}
                        <span className="text-xs text-muted-foreground">
                            Page {currentPage} of {lastPage}
                        </span>
                        {articles?.next_page_url ? (
                            <Link
                                href={articles.next_page_url}
                                className={buttonStyles({ variant: 'outline', size: 'sm' })}
                            >
                                Older stories
                            </Link>
                        ) : (
                            <span />
                        )}
                    </nav>
                )}
            </section>
        </PublicLayout>
    );
}
