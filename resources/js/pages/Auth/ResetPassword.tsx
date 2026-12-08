import { Head, Link, useForm } from '@inertiajs/react';
import { ArrowRight, LockKeyhole } from 'lucide-react';

import AuthLayout from '../../components/AuthLayout';
import Button from '../../components/ui/Button';
import { Field, Input } from '../../components/ui/Input';

interface Props {
    token: string;
    email?: string | null;
}

export default function ResetPassword({ token, email }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        token,
        email: email ?? '',
        password: '',
        password_confirmation: '',
    });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/reset-password');
    }

    return (
        <AuthLayout
            eyebrow="Account recovery"
            title="Choose a new password"
            description="Use at least 12 characters. Resetting your password signs out every other device."
            footer={
                <p>
                    Need a new link?{' '}
                    <Link href="/forgot-password" className="font-medium text-foreground hover:text-primary">
                        Request another
                    </Link>
                </p>
            }
        >
            <Head title="Reset password · PAAN" />

            <form className="space-y-5" onSubmit={submit} noValidate>
                <input type="hidden" value={data.token} readOnly />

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

                <Field label="New password" htmlFor="password" error={errors.password} hint="At least 12 characters">
                    <div className="relative">
                        <LockKeyhole className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            id="password"
                            type="password"
                            value={data.password}
                            onChange={(event) => setData('password', event.target.value)}
                            className="pl-9"
                            autoComplete="new-password"
                            autoFocus
                            required
                        />
                    </div>
                </Field>

                <Field
                    label="Confirm new password"
                    htmlFor="password_confirmation"
                    error={errors.password_confirmation}
                >
                    <Input
                        id="password_confirmation"
                        type="password"
                        value={data.password_confirmation}
                        onChange={(event) => setData('password_confirmation', event.target.value)}
                        autoComplete="new-password"
                        required
                    />
                </Field>

                <Button type="submit" size="lg" disabled={processing} className="w-full">
                    {processing ? 'Saving…' : 'Reset password'}
                    {!processing && <ArrowRight />}
                </Button>
            </form>
        </AuthLayout>
    );
}
