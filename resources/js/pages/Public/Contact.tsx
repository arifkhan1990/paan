import { Head, useForm, usePage } from '@inertiajs/react';
import { ArrowRight, Clock3, Mail, MapPin, MessageSquare } from 'lucide-react';

import PublicLayout from '../../components/PublicLayout';
import Button from '../../components/ui/Button';
import { Field, Input } from '../../components/ui/Input';

interface SharedProps {
    status?: string | null;
    [key: string]: unknown;
}

const details = [
    {
        icon: Mail,
        title: 'Email',
        lines: ['alumni@primeasia.edu.bd', 'membership@primeasia.edu.bd'],
    },
    {
        icon: MapPin,
        title: 'Association office',
        lines: ['CSE & CSIT Department', 'Primeasia University, Dhaka 1213'],
    },
    {
        icon: Clock3,
        title: 'Office hours',
        lines: ['Sunday – Thursday', '10:00 – 17:00 (Asia/Dhaka)'],
    },
];

export default function Contact() {
    const { status } = usePage<SharedProps>().props;
    const { data, setData, post, processing, errors, reset } = useForm({
        name: '',
        email: '',
        subject: '',
        message: '',
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/contact', {
            onSuccess: () => reset(),
        });
    }

    return (
        <PublicLayout>
            <Head title="Contact · PAAN" />

            <section className="border-b border-border">
                <div className="mx-auto w-full max-w-6xl px-5 py-14 sm:px-6 lg:py-20">
                    <p className="text-xs font-semibold uppercase tracking-[0.18em] text-primary">Contact</p>
                    <h1 className="mt-4 text-4xl font-semibold tracking-tight sm:text-5xl">Talk to the association</h1>
                    <p className="mt-4 max-w-2xl text-sm leading-relaxed text-muted-foreground">
                        Questions about membership, verification, events, or partnership? Send a message and the
                        association office will reply by email.
                    </p>
                </div>
            </section>

            <section className="mx-auto grid w-full max-w-6xl gap-10 px-5 py-14 sm:px-6 lg:grid-cols-[0.8fr_1.2fr] lg:py-20">
                <div className="space-y-4">
                    {details.map((detail) => (
                        <article key={detail.title} className="rounded-xl border border-border bg-card p-5">
                            <div className="flex items-center gap-2 text-sm font-medium">
                                <detail.icon className="size-4 text-primary" />
                                {detail.title}
                            </div>
                            {detail.lines.map((line) => (
                                <p key={line} className="mt-1.5 text-sm text-muted-foreground">
                                    {line}
                                </p>
                            ))}
                        </article>
                    ))}

                    <p className="rounded-xl border border-dashed border-border p-5 text-xs leading-relaxed text-muted-foreground">
                        Never send passwords, verification documents, or payment details through this form. Use the
                        member portal for account and membership actions.
                    </p>
                </div>

                <div className="rounded-xl border border-border bg-card p-6 shadow-xs sm:p-8">
                    <div className="flex items-center gap-2">
                        <MessageSquare className="size-4 text-primary" />
                        <h2 className="font-semibold">Send a message</h2>
                    </div>

                    {status && (
                        <div
                            role="status"
                            className="mt-4 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-700 dark:text-emerald-300"
                        >
                            {status}
                        </div>
                    )}

                    <form className="mt-6 space-y-5" onSubmit={submit} noValidate>
                        <div className="grid gap-5 sm:grid-cols-2">
                            <Field label="Your name" htmlFor="name" error={errors.name}>
                                <Input
                                    id="name"
                                    value={data.name}
                                    onChange={(event) => setData('name', event.target.value)}
                                    autoComplete="name"
                                    required
                                />
                            </Field>

                            <Field label="Email address" htmlFor="email" error={errors.email}>
                                <Input
                                    id="email"
                                    type="email"
                                    value={data.email}
                                    onChange={(event) => setData('email', event.target.value)}
                                    autoComplete="email"
                                    required
                                />
                            </Field>
                        </div>

                        <Field label="Subject" htmlFor="subject" error={errors.subject}>
                            <Input
                                id="subject"
                                value={data.subject}
                                onChange={(event) => setData('subject', event.target.value)}
                                placeholder="Membership, verification, events…"
                                required
                            />
                        </Field>

                        <Field label="Message" htmlFor="message" error={errors.message}>
                            <textarea
                                id="message"
                                value={data.message}
                                onChange={(event) => setData('message', event.target.value)}
                                rows={7}
                                required
                                className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm text-foreground shadow-xs transition-colors placeholder:text-muted-foreground/70 focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/30"
                            />
                        </Field>

                        <Button type="submit" size="lg" disabled={processing} className="w-full sm:w-auto">
                            {processing ? 'Sending…' : 'Send message'}
                            {!processing && <ArrowRight />}
                        </Button>
                    </form>
                </div>
            </section>
        </PublicLayout>
    );
}
