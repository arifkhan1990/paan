import { Head } from '@inertiajs/react';
import { Compass, Flag, Globe2, GraduationCap, HandHeart, Users } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import { buttonStyles } from '../../components/ui/Button';

interface Props {
    page?: { title?: string | null; body?: string | null } | null;
}

const objectives = [
    {
        icon: Users,
        title: 'An authoritative registry',
        text: 'Maintain one verified record of CSE & CSIT graduates, their academic history, and professional journey.',
    },
    {
        icon: Globe2,
        title: 'A global professional network',
        text: 'Connect alumni across countries, industries, and chapters so opportunity travels with the community.',
    },
    {
        icon: GraduationCap,
        title: 'Mentorship that compounds',
        text: 'Link students and early-career graduates with alumni who can guide the next step.',
    },
    {
        icon: HandHeart,
        title: 'Transparent stewardship',
        text: 'Digitise association governance, finance, and programmes with auditable records.',
    },
];

const history = [
    {
        year: '2017',
        title: 'The first cohort graduates',
        text: 'CSE & CSIT graduates begin building an informal professional network across Dhaka and beyond.',
    },
    {
        year: '2024',
        title: 'Association formalises',
        text: 'Alumni volunteers agree on a constitution, membership categories, and a chapter model.',
    },
    {
        year: '2026',
        title: 'PAAN goes live',
        text: 'A member-governed platform launches with verification, directory, mentorship, events, and finance.',
    },
];

export default function About({ page }: Props) {
    return (
        <PublicLayout>
            <Head title="About · PAAN" />

            <section className="relative overflow-hidden border-b border-border">
                <div className="pointer-events-none absolute inset-0 bg-grid" aria-hidden />
                <div className="relative mx-auto w-full max-w-6xl px-5 py-16 sm:px-6 lg:py-24">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">
                        About the association
                    </p>
                    <h1 className="mt-4 max-w-3xl text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                        {page?.title || 'A professional home for Primeasia CSE & CSIT graduates'}
                    </h1>
                    <p className="mt-5 max-w-2xl text-base leading-relaxed text-muted-foreground">
                        Primeasia Alumni Network (PAAN) is an independent, association-owned platform for the CSE &amp;
                        CSIT community. It preserves academic identity, supports professional growth, and gives every
                        graduate a way to contribute back to the university they came from.
                    </p>

                    {page?.body && (
                        <div className="mt-10 max-w-3xl whitespace-pre-line text-sm leading-relaxed text-muted-foreground">
                            {page.body}
                        </div>
                    )}

                    <div className="mt-10 flex flex-wrap gap-3">
                        <a href="/register" className={buttonStyles()}>
                            Join the network
                        </a>
                        <a href="/contact" className={buttonStyles({ variant: 'outline' })}>
                            Talk to the association
                        </a>
                    </div>
                </div>
            </section>

            <section className="mx-auto grid w-full max-w-6xl gap-10 px-5 py-16 sm:px-6 lg:grid-cols-2 lg:py-24">
                <article className="rounded-xl border border-border bg-card p-8 shadow-xs">
                    <span className="grid size-10 place-items-center rounded-lg bg-primary-muted text-primary">
                        <Compass className="size-5" />
                    </span>
                    <h2 className="mt-5 text-xl font-semibold tracking-tight">Mission</h2>
                    <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                        Build a trusted, global alumni ecosystem that connects Primeasia graduates to one another, to
                        students, and to the university — with verified identity and accountable governance at its core.
                    </p>
                </article>

                <article className="rounded-xl border border-border bg-card p-8 shadow-xs">
                    <span className="grid size-10 place-items-center rounded-lg bg-primary-muted text-primary">
                        <Flag className="size-5" />
                    </span>
                    <h2 className="mt-5 text-xl font-semibold tracking-tight">Vision</h2>
                    <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
                        A community where every graduate can find a mentor, a collaborator, or a career opportunity —
                        and where the association can serve members with the same professionalism as any international
                        alumni institution.
                    </p>
                </article>
            </section>

            <section className="border-y border-border bg-muted/30">
                <div className="mx-auto w-full max-w-6xl px-5 py-16 sm:px-6 lg:py-20">
                    <h2 className="text-2xl font-semibold tracking-tight">What the association does</h2>
                    <div className="mt-8 grid gap-5 sm:grid-cols-2">
                        {objectives.map((item) => (
                            <article key={item.title} className="rounded-xl border border-border bg-card p-6">
                                <item.icon className="size-5 text-primary" />
                                <h3 className="mt-4 font-semibold">{item.title}</h3>
                                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{item.text}</p>
                            </article>
                        ))}
                    </div>
                </div>
            </section>

            <section className="mx-auto w-full max-w-6xl px-5 py-16 sm:px-6 lg:py-20">
                <h2 className="text-2xl font-semibold tracking-tight">Our story</h2>
                <ol className="mt-8 space-y-6 border-l border-border pl-6">
                    {history.map((item) => (
                        <li key={item.year} className="relative">
                            <span className="absolute -left-[31px] top-1 size-2.5 rounded-full bg-primary ring-4 ring-background" />
                            <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">
                                {item.year}
                            </p>
                            <h3 className="mt-1 font-semibold">{item.title}</h3>
                            <p className="mt-1 max-w-2xl text-sm leading-relaxed text-muted-foreground">{item.text}</p>
                        </li>
                    ))}
                </ol>
            </section>
        </PublicLayout>
    );
}
