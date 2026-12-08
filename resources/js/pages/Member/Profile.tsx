import { Briefcase, Building2, Eye, EyeOff, GraduationCap, MapPin, Sparkles } from 'lucide-react';

import AppLayout from '../../components/AppLayout';
import Avatar from '../../components/ui/Avatar';
import Badge from '../../components/ui/Badge';
import { Card, CardContent, CardHeader, CardTitle } from '../../components/ui/Card';
import PageHeader from '../../components/ui/PageHeader';
import { Progress } from '../../components/ui/Progress';
import { formatDate } from '../../lib/utils';
import { useAuth } from '../../components/useAuth';

interface Employment {
    id: string;
    company: string;
    title: string;
    is_current?: boolean;
    start_date?: string | null;
    end_date?: string | null;
}

interface Education {
    id: string;
    institution: string;
    degree: string;
    field_of_study?: string | null;
}

interface Skill {
    id: string;
    name: string;
    level?: string | null;
}

interface Profile {
    id?: string;
    headline?: string | null;
    bio?: string | null;
    country?: string | null;
    city?: string | null;
    industry?: string | null;
    current_company?: string | null;
    job_title?: string | null;
    expertise?: string | null;
    is_directory_visible?: boolean;
    completeness?: number;
    employments?: Employment[] | null;
    educations?: Education[] | null;
    skills?: Skill[] | null;
}

interface Props {
    profile: Profile;
}

export default function Profile({ profile }: Props) {
    const user = useAuth();
    const completeness = profile.completeness ?? 0;
    const location = [profile.city, profile.country].filter(Boolean).join(', ');

    return (
        <AppLayout>
            <PageHeader
                eyebrow="Account"
                title="My profile"
                description="This is how verified alumni see you in the directory."
                actions={
                    <Badge variant={profile.is_directory_visible ? 'success' : 'neutral'}>
                        {profile.is_directory_visible ? (
                            <>
                                <Eye className="size-3" /> Listed in directory
                            </>
                        ) : (
                            <>
                                <EyeOff className="size-3" /> Private profile
                            </>
                        )}
                    </Badge>
                }
            />

            {/* Identity header */}
            <section className="mt-7 overflow-hidden rounded-xl border border-border bg-card shadow-xs">
                <div className="h-24 bg-sidebar sm:h-28">
                    <div className="h-full w-full opacity-40 [background-image:radial-gradient(circle_at_10%_40%,rgba(52,211,153,0.5),transparent_35%),radial-gradient(circle_at_70%_10%,rgba(16,185,129,0.4),transparent_40%)]" />
                </div>
                <div className="relative px-5 pb-6 sm:px-6">
                    <div className="absolute left-5 top-0 -translate-y-1/2 sm:left-6">
                        <Avatar name={user?.name} size="xl" className="rounded-2xl ring-4 ring-card" />
                    </div>

                    <div className="flex flex-wrap items-end justify-between gap-4 pt-14">
                        <div>
                            <h2 className="text-xl font-semibold tracking-tight">{user?.name ?? 'PAAN member'}</h2>
                            <p className="text-sm text-muted-foreground">
                                {[profile.job_title, profile.current_company].filter(Boolean).join(' at ') ||
                                    'Add your current role'}
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                            {location && (
                                <span className="inline-flex items-center gap-1.5">
                                    <MapPin className="size-3.5" /> {location}
                                </span>
                            )}
                            {profile.industry && (
                                <span className="inline-flex items-center gap-1.5">
                                    <Building2 className="size-3.5" /> {profile.industry}
                                </span>
                            )}
                        </div>
                    </div>

                    <p className="mt-4 max-w-3xl text-[15px] font-medium">
                        {profile.headline || 'Add a professional headline so alumni know how to collaborate with you.'}
                    </p>
                    <p className="mt-2 max-w-3xl whitespace-pre-line text-sm leading-relaxed text-muted-foreground">
                        {profile.bio ||
                            'Write a short professional biography — what you do, what you care about, and how fellow graduates can reach out.'}
                    </p>
                </div>
            </section>

            <div className="mt-6 grid gap-6 lg:grid-cols-[1.6fr_1fr]">
                <div className="space-y-6">
                    {/* Experience */}
                    <Card>
                        <CardHeader className="flex-row items-center gap-2">
                            <Briefcase className="size-4 text-muted-foreground" />
                            <CardTitle>Experience</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <ol className="relative space-y-6 border-l border-border pl-5">
                                {(profile.employments ?? []).map((employment) => (
                                    <li key={employment.id} className="relative">
                                        <span className="absolute -left-[26px] top-1.5 size-2.5 rounded-full border-2 border-card bg-primary ring-2 ring-primary/15" />
                                        <p className="font-medium">{employment.title}</p>
                                        <p className="text-sm text-muted-foreground">{employment.company}</p>
                                        <p className="mt-1 text-xs text-muted-foreground/80">
                                            {formatDate(employment.start_date, { month: 'short', year: 'numeric' })} —{' '}
                                            {employment.is_current
                                                ? 'Present'
                                                : formatDate(employment.end_date, { month: 'short', year: 'numeric' })}
                                        </p>
                                    </li>
                                ))}
                            </ol>
                            {(profile.employments ?? []).length === 0 && (
                                <p className="rounded-lg border border-dashed border-border p-5 text-center text-sm text-muted-foreground">
                                    No experience added yet.
                                </p>
                            )}
                        </CardContent>
                    </Card>

                    {/* Education */}
                    <Card>
                        <CardHeader className="flex-row items-center gap-2">
                            <GraduationCap className="size-4 text-muted-foreground" />
                            <CardTitle>Education</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <ul className="space-y-4">
                                {(profile.educations ?? []).map((education) => (
                                    <li key={education.id} className="flex items-start gap-3">
                                        <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
                                            <GraduationCap className="size-4" />
                                        </span>
                                        <div>
                                            <p className="font-medium">{education.degree}</p>
                                            <p className="text-sm text-muted-foreground">
                                                {education.institution}
                                                {education.field_of_study ? ` · ${education.field_of_study}` : ''}
                                            </p>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                            {(profile.educations ?? []).length === 0 && (
                                <p className="rounded-lg border border-dashed border-border p-5 text-center text-sm text-muted-foreground">
                                    No additional education added yet.
                                </p>
                            )}
                        </CardContent>
                    </Card>
                </div>

                <div className="space-y-6">
                    {/* Completion */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Profile strength</CardTitle>
                            <p className="text-sm text-muted-foreground">
                                Complete profiles get found first in the directory.
                            </p>
                        </CardHeader>
                        <CardContent>
                            <div className="flex items-end justify-between">
                                <p className="text-3xl font-semibold tabular-nums">{completeness}%</p>
                                <Badge variant={completeness >= 80 ? 'success' : 'brand'}>
                                    <Sparkles className="size-3" />
                                    {completeness >= 80 ? 'Strong' : 'Growing'}
                                </Badge>
                            </div>
                            <Progress value={completeness} className="mt-3" label="Profile completion" />
                            <ul className="mt-4 space-y-2 text-sm text-muted-foreground">
                                <li className="flex items-center gap-2">
                                    <span className="size-1.5 rounded-full bg-primary" /> Experience history
                                </li>
                                <li className="flex items-center gap-2">
                                    <span className="size-1.5 rounded-full bg-primary" /> Education record
                                </li>
                                <li className="flex items-center gap-2">
                                    <span className="size-1.5 rounded-full bg-primary" /> Skills &amp; expertise
                                </li>
                            </ul>
                        </CardContent>
                    </Card>

                    {/* Skills */}
                    <Card>
                        <CardHeader>
                            <CardTitle>Skills &amp; expertise</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <div className="flex flex-wrap gap-1.5">
                                {(profile.skills ?? []).map((skill) => (
                                    <span
                                        key={skill.id}
                                        className="rounded-md border border-border bg-muted/50 px-2.5 py-1 text-xs font-medium text-foreground/80"
                                    >
                                        {skill.name}
                                    </span>
                                ))}
                            </div>
                            {(profile.skills ?? []).length === 0 && (
                                <p className="text-sm text-muted-foreground">No skills added yet.</p>
                            )}
                            {profile.expertise && (
                                <p className="mt-4 border-t border-border pt-4 text-sm text-muted-foreground">
                                    {profile.expertise}
                                </p>
                            )}
                        </CardContent>
                    </Card>

                    <div className="rounded-xl border border-dashed border-border bg-muted/30 p-4 text-xs leading-relaxed text-muted-foreground">
                        Profile details are updated through the secure member API{' '}
                        <code className="rounded bg-card px-1 py-0.5 text-[11px] text-foreground/80">
                            PUT /api/v1/profiles/me
                        </code>
                        . Contact the platform team if you need help with a correction.
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
