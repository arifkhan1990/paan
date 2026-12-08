import { GraduationCap, Sparkles, Users } from 'lucide-react';

import AppLayout from '../../components/AppLayout';
import Avatar from '../../components/ui/Avatar';
import Badge from '../../components/ui/Badge';
import PageHeader, { EmptyState } from '../../components/ui/PageHeader';

interface User {
    name: string;
}

interface MentorProfile {
    id: string;
    headline: string;
    expertise: string;
    capacity?: number;
    user?: User | null;
}

interface Props {
    mentors: MentorProfile[] | null;
}

export default function Mentorship({ mentors }: Props) {
    const all = mentors ?? [];

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Programmes"
                title="Mentorship programme"
                description="Alumni mentors support students and fellow graduates with career guidance, technical depth, and professional networks."
                actions={
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-border bg-card px-3 py-1.5 text-xs text-muted-foreground shadow-xs">
                        <Users className="size-3.5" /> {all.length} mentors available
                    </span>
                }
            />

            <div className="mt-7 grid gap-4 md:grid-cols-2">
                {all.map((mentor) => (
                    <article
                        key={mentor.id}
                        className="flex flex-col rounded-xl border border-border bg-card p-6 shadow-xs transition-colors hover:border-primary/30"
                    >
                        <div className="flex items-start gap-4">
                            <Avatar name={mentor.user?.name} size="lg" />
                            <div className="min-w-0">
                                <h2 className="truncate font-semibold">{mentor.user?.name || 'Alumni mentor'}</h2>
                                <p className="mt-0.5 line-clamp-2 text-sm text-muted-foreground">{mentor.headline}</p>
                            </div>
                        </div>

                        <p className="mt-4 flex-1 text-sm leading-relaxed text-foreground/80">{mentor.expertise}</p>

                        <div className="mt-5 flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
                            <Badge variant="success">
                                <Sparkles className="size-3" /> Open to mentoring
                            </Badge>
                            <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                                <GraduationCap className="size-3.5" /> Capacity: {mentor.capacity ?? 1} mentee
                                {(mentor.capacity ?? 1) === 1 ? '' : 's'}
                            </span>
                        </div>
                    </article>
                ))}
            </div>

            {all.length === 0 && (
                <EmptyState
                    className="mt-7"
                    icon={<GraduationCap />}
                    title="No mentors are available right now"
                    description="Mentor availability is refreshed each term. Check back soon, or join the directory to offer your own guidance."
                />
            )}
        </AppLayout>
    );
}
