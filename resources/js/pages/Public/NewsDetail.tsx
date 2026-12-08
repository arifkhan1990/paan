import { Head, Link } from '@inertiajs/react';
import { ArrowLeft, CalendarDays } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import { formatDate } from '../../lib/utils';

interface Props {
    article: {
        id: string;
        title: string;
        slug: string;
        excerpt?: string | null;
        body: string;
        category?: string | null;
        published_at?: string | null;
    };
}

export default function NewsDetail({ article }: Props) {
    return (
        <PublicLayout>
            <Head title={`${article.title} · PAAN`} />

            <article className="mx-auto w-full max-w-3xl px-5 py-14 sm:px-6 lg:py-20">
                <Link
                    href="/news"
                    className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-primary"
                >
                    <ArrowLeft className="size-3.5" /> All news
                </Link>

                <header className="mt-8">
                    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                        <CalendarDays className="size-3.5" />
                        {formatDate(article.published_at)}
                        {article.category && (
                            <span className="rounded-full bg-muted px-2 py-0.5">{article.category}</span>
                        )}
                    </div>
                    <h1 className="mt-4 text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
                        {article.title}
                    </h1>
                    {article.excerpt && (
                        <p className="mt-4 text-base leading-relaxed text-muted-foreground">{article.excerpt}</p>
                    )}
                </header>

                <div className="mt-10 border-t border-border pt-8">
                    <div className="whitespace-pre-line text-[15px] leading-7 text-foreground/85">{article.body}</div>
                </div>

                <footer className="mt-12 rounded-xl border border-border bg-card p-6">
                    <p className="text-sm font-medium">Questions about this update?</p>
                    <p className="mt-1 text-sm text-muted-foreground">
                        The association office is happy to help.{' '}
                        <Link href="/contact" className="font-medium text-primary hover:underline">
                            Contact us
                        </Link>
                        .
                    </p>
                </footer>
            </article>
        </PublicLayout>
    );
}
