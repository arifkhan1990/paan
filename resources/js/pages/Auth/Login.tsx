import { useForm, usePage } from '@inertiajs/react';
import { ArrowRight, Eye, EyeOff, LockKeyhole, Mail, ShieldCheck, Sparkles } from 'lucide-react';
import { useState } from 'react';

import Brand from '../../components/Brand';
import Button from '../../components/ui/Button';
import { Field, Input } from '../../components/ui/Input';
import ThemeToggle from '../../components/ThemeToggle';

interface Props {
    [key: string]: unknown;
    challengeToken?: string;
    enrollmentRequired?: boolean;
    email?: string;
}

type Stage = 'credentials' | 'verify' | 'enroll' | 'done';

interface Enrollment {
    secret: string;
    otpauth_uri: string;
    recovery_codes: string[];
}

function csrfToken(): string {
    const cookie = document.cookie.split('; ').find((row) => row.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

async function challengeRequest(path: string, body: Record<string, unknown>) {
    const response = await fetch(path, {
        method: 'POST',
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-XSRF-TOKEN': csrfToken(),
        },
        body: JSON.stringify(body),
    });
    const payload = (await response.json()) as Record<string, unknown>;

    return { ok: response.ok, payload };
}

export default function Login() {
    const { challengeToken, enrollmentRequired, email } = usePage<Props>().props;
    const { data, setData, post, processing, errors, setError, clearErrors } = useForm({
        email: email ?? '',
        password: '',
        remember: false,
        mfa_code: '',
    });
    const [showPassword, setShowPassword] = useState(false);
    const [stage, setStage] = useState<Stage>(challengeToken ? 'verify' : 'credentials');
    const [enrollment, setEnrollment] = useState<Enrollment | null>(null);
    const [challengeError, setChallengeError] = useState('');
    const [busy, setBusy] = useState(false);

    async function submit(event: React.FormEvent) {
        event.preventDefault();
        setChallengeError('');

        if (stage === 'credentials') {
            post('/login');

            return;
        }

        if (!challengeToken) {
            return;
        }

        setBusy(true);
        clearErrors();

        try {
            if (stage === 'verify' && enrollmentRequired) {
                const result = await challengeRequest('/api/v1/auth/mfa/enroll', {
                    challenge_token: challengeToken,
                });
                if (!result.ok) {
                    setChallengeError('The enrolment challenge is no longer valid. Sign in again.');

                    return;
                }
                setEnrollment(result.payload as unknown as Enrollment);
                setStage('enroll');

                return;
            }

            if (stage === 'enroll') {
                const result = await challengeRequest('/api/v1/auth/mfa/enroll/confirm', {
                    challenge_token: challengeToken,
                    code: data.mfa_code,
                });
                if (!result.ok) {
                    setError('mfa_code', 'That code did not match your authenticator app.');

                    return;
                }
                setStage('done');

                return;
            }

            const result = await challengeRequest('/api/v1/auth/mfa/challenge', {
                challenge_token: challengeToken,
                code: data.mfa_code,
            });
            if (!result.ok) {
                setError('mfa_code', 'That code was rejected. Try the next one from your app.');

                return;
            }
            window.location.href = '/dashboard';
        } catch {
            setChallengeError('The second-factor service is unavailable. Please try again.');
        } finally {
            setBusy(false);
        }
    }

    const verifying = stage !== 'credentials';

    return (
        <div className="grid min-h-screen bg-background lg:grid-cols-[1.05fr_1fr]">
            {/* Brand panel */}
            <aside className="relative hidden overflow-hidden bg-sidebar p-12 lg:flex lg:flex-col lg:justify-between">
                <div
                    className="pointer-events-none absolute inset-0 opacity-30 [background-image:radial-gradient(circle_at_15%_10%,rgba(52,211,153,0.45),transparent_40%),radial-gradient(circle_at_85%_85%,rgba(16,185,129,0.25),transparent_45%)]"
                    aria-hidden
                />
                <div className="relative">
                    <Brand inverted />
                </div>

                <div className="relative max-w-md">
                    <p className="font-display text-3xl leading-snug text-white sm:text-4xl">
                        “The alumni network turned my degree into a career-long professional family.”
                    </p>
                    <div className="mt-6 flex items-center gap-3">
                        <span className="grid size-10 place-items-center rounded-full bg-white/10 text-sm font-semibold text-white ring-1 ring-white/15">
                            AR
                        </span>
                        <div>
                            <p className="text-sm font-medium text-white">Alumna, CSE 2016</p>
                            <p className="text-xs text-white/60">Software engineer · Toronto chapter</p>
                        </div>
                    </div>
                </div>

                <div className="relative grid max-w-md grid-cols-3 gap-4 border-t border-white/10 pt-6">
                    {[
                        { value: '100%', label: 'Verified members' },
                        { value: '24/7', label: 'Directory access' },
                        { value: 'Free', label: 'Lifetime account' },
                    ].map((stat) => (
                        <div key={stat.label}>
                            <p className="text-xl font-semibold text-white">{stat.value}</p>
                            <p className="mt-0.5 text-[11px] text-white/60">{stat.label}</p>
                        </div>
                    ))}
                </div>
            </aside>

            {/* Form panel */}
            <main className="flex flex-col">
                <div className="flex h-16 items-center justify-between px-5 sm:px-8 lg:px-12">
                    <div className="lg:hidden">
                        <Brand />
                    </div>
                    <div className="hidden text-xs text-muted-foreground lg:block">Member portal · Secure sign-in</div>
                    <ThemeToggle />
                </div>

                <div className="flex flex-1 items-center justify-center px-5 py-10 sm:px-8 lg:px-12">
                    <div className="w-full max-w-sm">
                        <span className="inline-flex items-center gap-1.5 rounded-full bg-primary-muted px-3 py-1 text-xs font-medium text-primary">
                            <ShieldCheck className="size-3.5" /> Verified alumni only
                        </span>

                        <h1 className="mt-5 text-3xl font-semibold tracking-tight">
                            {stage === 'done' ? 'Two-factor enabled' : 'Welcome back'}
                        </h1>
                        <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
                            {stage === 'done'
                                ? 'Your authenticator is active. Sign in again with a fresh code from the app.'
                                : verifying
                                  ? enrollmentRequired
                                      ? 'Your role requires two-factor authentication. Scan the setup key, then confirm with a code.'
                                      : 'Enter the six-digit code from your authenticator app to finish signing in.'
                                  : 'Sign in with the email address linked to your verified membership.'}
                        </p>

                        {challengeError && <p className="mt-3 text-sm text-destructive">{challengeError}</p>}

                        {stage === 'enroll' && enrollment && (
                            <div className="mt-6 space-y-3 rounded-lg border border-border bg-muted/40 p-4 text-xs">
                                <p className="font-medium">Add this key to your authenticator app</p>
                                <code className="block break-all font-mono text-[11px]">{enrollment.secret}</code>
                                <p className="break-all text-muted-foreground">{enrollment.otpauth_uri}</p>
                                <div>
                                    <p className="font-medium">Recovery codes — save them now</p>
                                    <div className="mt-1 grid grid-cols-2 gap-1 font-mono">
                                        {enrollment.recovery_codes.map((code) => (
                                            <span key={code}>{code}</span>
                                        ))}
                                    </div>
                                </div>
                            </div>
                        )}

                        <form className="mt-8 space-y-5" onSubmit={submit} noValidate>
                            {!verifying && (
                                <>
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
                                                autoFocus
                                                required
                                            />
                                        </div>
                                    </Field>

                                    <Field label="Password" htmlFor="password" error={errors.password}>
                                        <div className="relative">
                                            <LockKeyhole className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                                            <Input
                                                id="password"
                                                type={showPassword ? 'text' : 'password'}
                                                value={data.password}
                                                onChange={(event) => setData('password', event.target.value)}
                                                className="px-9"
                                                autoComplete="current-password"
                                                required
                                            />
                                            <button
                                                type="button"
                                                onClick={() => setShowPassword((value) => !value)}
                                                aria-label={showPassword ? 'Hide password' : 'Show password'}
                                                className="absolute right-2 top-1/2 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                                            >
                                                {showPassword ? (
                                                    <EyeOff className="size-4" />
                                                ) : (
                                                    <Eye className="size-4" />
                                                )}
                                            </button>
                                        </div>
                                    </Field>
                                </>
                            )}

                            {stage !== 'done' && (
                                <Field
                                    label={stage === 'credentials' ? 'Authentication code' : 'Six-digit code'}
                                    htmlFor="mfa_code"
                                    error={errors.mfa_code}
                                    hint={stage === 'credentials' ? 'Only if 2FA is enabled' : undefined}
                                >
                                    <Input
                                        id="mfa_code"
                                        inputMode="numeric"
                                        value={data.mfa_code}
                                        onChange={(event) =>
                                            setData('mfa_code', event.target.value.replace(/\D/g, '').slice(0, 6))
                                        }
                                        autoComplete="one-time-code"
                                        placeholder="123 456"
                                        className="tracking-[0.2em] tabular-nums"
                                    />
                                </Field>
                            )}

                            {stage !== 'done' && (
                                <div className="flex items-center justify-between gap-3">
                                    {!verifying ? (
                                        <label className="flex items-center gap-2 text-sm text-muted-foreground select-none">
                                            <input
                                                type="checkbox"
                                                checked={data.remember}
                                                onChange={(event) => setData('remember', event.target.checked)}
                                                className="size-4 rounded border-input accent-[var(--primary)]"
                                            />
                                            Keep me signed in
                                        </label>
                                    ) : (
                                        <span />
                                    )}
                                    <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                                        <Sparkles className="size-3.5" /> Session protected
                                    </span>
                                </div>
                            )}

                            {stage === 'done' ? (
                                <a
                                    href="/login"
                                    className="inline-block text-sm font-medium text-primary hover:underline"
                                >
                                    Back to sign in →
                                </a>
                            ) : (
                                <Button type="submit" size="lg" disabled={processing || busy} className="w-full">
                                    {processing || busy
                                        ? 'Working…'
                                        : verifying
                                          ? stage === 'verify' && enrollmentRequired
                                              ? 'Set up two-factor'
                                              : stage === 'enroll'
                                                ? 'Confirm code'
                                                : 'Verify code'
                                          : 'Sign in'}
                                    {!processing && !busy && <ArrowRight />}
                                </Button>
                            )}
                        </form>

                        <p className="mt-8 border-t border-border pt-6 text-sm leading-relaxed text-muted-foreground">
                            New to PAAN?{' '}
                            <a href="/register" className="font-medium text-foreground hover:text-primary">
                                Create an account
                            </a>{' '}
                            to start membership verification.
                        </p>

                        <p className="mt-6 text-center text-xs text-muted-foreground">
                            <a href="/" className="font-medium text-foreground hover:text-primary">
                                ← Back to the public site
                            </a>
                        </p>
                    </div>
                </div>
            </main>
        </div>
    );
}
