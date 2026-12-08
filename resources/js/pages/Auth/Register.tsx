import { Head, Link, useForm } from '@inertiajs/react';
import { ArrowRight, Eye, EyeOff, LockKeyhole, Mail, UserRound } from 'lucide-react';
import { useState } from 'react';

import AuthLayout from '../../components/AuthLayout';
import Button from '../../components/ui/Button';
import { Field, Input } from '../../components/ui/Input';

interface RegisterForm {
    name: string;
    email: string;
    password: string;
    password_confirmation: string;
    consent: { terms: boolean; privacy: boolean; marketing: boolean; policy_version: string };
}

export default function Register() {
    const { data, setData, post, processing, errors } = useForm<RegisterForm>({
        name: '',
        email: '',
        password: '',
        password_confirmation: '',
        consent: { terms: false, privacy: false, marketing: false, policy_version: '2026-01' },
    });
    const [showPassword, setShowPassword] = useState(false);

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/register');
    }

    function consent(key: 'terms' | 'privacy' | 'marketing', value: boolean) {
        setData('consent', { ...data.consent, [key]: value });
    }

    return (
        <AuthLayout
            eyebrow="Registration"
            title="Create your account"
            description="Register with the email address your department knows you by. Membership is activated only after the association verifies your academic record."
            footer={
                <p>
                    Already registered?{' '}
                    <Link href="/login" className="font-medium text-foreground hover:text-primary">
                        Sign in
                    </Link>
                </p>
            }
        >
            <Head title="Register · PAAN" />

            <form className="space-y-5" onSubmit={submit} noValidate>
                <Field label="Full name" htmlFor="name" error={errors.name}>
                    <div className="relative">
                        <UserRound className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            id="name"
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            className="pl-9"
                            autoComplete="name"
                            placeholder="Your full name"
                            required
                        />
                    </div>
                </Field>

                <Field label="Email address" htmlFor="email" error={errors.email}>
                    <div className="relative">
                        <Mail className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            id="email"
                            type="email"
                            value={data.email}
                            onChange={(event) => setData('email', event.target.value)}
                            className="pl-9"
                            autoComplete="email"
                            placeholder="you@example.com"
                            required
                        />
                    </div>
                </Field>

                <Field label="Password" htmlFor="password" error={errors.password} hint="At least 12 characters">
                    <div className="relative">
                        <LockKeyhole className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            id="password"
                            type={showPassword ? 'text' : 'password'}
                            value={data.password}
                            onChange={(event) => setData('password', event.target.value)}
                            className="px-9"
                            autoComplete="new-password"
                            required
                        />
                        <button
                            type="button"
                            onClick={() => setShowPassword((value) => !value)}
                            aria-label={showPassword ? 'Hide password' : 'Show password'}
                            className="absolute right-2 top-1/2 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                        >
                            {showPassword ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
                        </button>
                    </div>
                </Field>

                <Field label="Confirm password" htmlFor="password_confirmation" error={errors.password_confirmation}>
                    <Input
                        id="password_confirmation"
                        type={showPassword ? 'text' : 'password'}
                        value={data.password_confirmation}
                        onChange={(event) => setData('password_confirmation', event.target.value)}
                        autoComplete="new-password"
                        required
                    />
                </Field>

                <div className="space-y-3 rounded-lg border border-border bg-muted/40 p-4 text-sm">
                    <label className="flex items-start gap-2.5">
                        <input
                            type="checkbox"
                            checked={data.consent.terms}
                            onChange={(event) => consent('terms', event.target.checked)}
                            className="mt-0.5 size-4 rounded border-input accent-[var(--primary)]"
                        />
                        <span className="text-muted-foreground">
                            I accept the association’s <span className="text-foreground">terms of membership</span>.
                        </span>
                    </label>
                    {errors['consent.terms'] && (
                        <p className="text-xs font-medium text-danger">{errors['consent.terms']}</p>
                    )}

                    <label className="flex items-start gap-2.5">
                        <input
                            type="checkbox"
                            checked={data.consent.privacy}
                            onChange={(event) => consent('privacy', event.target.checked)}
                            className="mt-0.5 size-4 rounded border-input accent-[var(--primary)]"
                        />
                        <span className="text-muted-foreground">
                            I have read the <span className="text-foreground">privacy policy</span>.
                        </span>
                    </label>
                    {errors['consent.privacy'] && (
                        <p className="text-xs font-medium text-danger">{errors['consent.privacy']}</p>
                    )}

                    <label className="flex items-start gap-2.5">
                        <input
                            type="checkbox"
                            checked={data.consent.marketing}
                            onChange={(event) => consent('marketing', event.target.checked)}
                            className="mt-0.5 size-4 rounded border-input accent-[var(--primary)]"
                        />
                        <span className="text-muted-foreground">Send me association news and event invitations.</span>
                    </label>
                </div>

                <Button type="submit" size="lg" disabled={processing} className="w-full">
                    {processing ? 'Creating account…' : 'Create account'}
                    {!processing && <ArrowRight />}
                </Button>
            </form>
        </AuthLayout>
    );
}
