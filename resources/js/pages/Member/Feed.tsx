import { Globe2, Heart, MessageCircle, MessagesSquare, Users } from 'lucide-react';

import AppLayout from '../../components/AppLayout';
import Avatar from '../../components/ui/Avatar';
import Badge from '../../components/ui/Badge';
import PageHeader, { EmptyState } from '../../components/ui/PageHeader';
import { humanize, relativeTime } from '../../lib/utils';

interface User {
    name: string;
}

interface Comment {
    id: string;
    body: string;
}

interface Reaction {
    id: string;
    type: string;
}

interface Post {
    id: string;
    body: string;
    visibility: string;
    created_at: string;
    user?: User | null;
    comments?: Comment[] | null;
    reactions?: Reaction[] | null;
}

interface Props {
    posts: Post[] | null;
}

export default function Feed({ posts }: Props) {
    const all = posts ?? [];
    const contributors = new Set(all.map((post) => post.user?.name).filter(Boolean)).size;

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Community"
                title="Community feed"
                description="Updates, opportunities, and conversations shared by verified alumni."
                actions={
                    <div className="flex items-center gap-2 text-xs text-muted-foreground">
                        <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 shadow-xs">
                            <Users className="size-3.5" /> {contributors} contributors
                        </span>
                        <span className="hidden items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 shadow-xs sm:inline-flex">
                            <MessagesSquare className="size-3.5" /> {all.length} posts
                        </span>
                    </div>
                }
            />

            <div className="mx-auto mt-7 max-w-3xl">
                {all.length > 0 ? (
                    <div className="space-y-4">
                        {all.map((post) => (
                            <article
                                key={post.id}
                                className="rounded-xl border border-border bg-card p-5 shadow-xs transition-colors hover:border-border/80 sm:p-6"
                            >
                                <header className="flex items-start justify-between gap-3">
                                    <div className="flex items-center gap-3">
                                        <Avatar name={post.user?.name} size="md" />
                                        <div>
                                            <p className="text-sm font-semibold">{post.user?.name || 'PAAN member'}</p>
                                            <p className="text-xs text-muted-foreground">
                                                {relativeTime(post.created_at)}
                                                {post.visibility && post.visibility !== 'public' && (
                                                    <span className="ml-2 inline-flex items-center gap-1">
                                                        <Globe2 className="size-3" /> {humanize(post.visibility)}
                                                    </span>
                                                )}
                                            </p>
                                        </div>
                                    </div>
                                    <Badge variant="brand">Verified</Badge>
                                </header>

                                <p className="mt-4 whitespace-pre-line text-[15px] leading-relaxed text-foreground/90">
                                    {post.body}
                                </p>

                                <footer className="mt-5 flex items-center gap-5 border-t border-border pt-4 text-xs text-muted-foreground">
                                    <span className="inline-flex items-center gap-1.5">
                                        <Heart className="size-4" /> {(post.reactions ?? []).length} reactions
                                    </span>
                                    <span className="inline-flex items-center gap-1.5">
                                        <MessageCircle className="size-4" /> {(post.comments ?? []).length} comments
                                    </span>
                                </footer>
                            </article>
                        ))}
                    </div>
                ) : (
                    <EmptyState
                        icon={<MessagesSquare />}
                        title="The community feed is quiet right now"
                        description="When alumni share updates, opportunities, or questions, they will appear here."
                    />
                )}
            </div>
        </AppLayout>
    );
}
