import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { ArrowRight, Mail } from 'lucide-react';

import AuthLayout from '../../components/AuthLayout';
import Button from '../../components/ui/Button';
import { Field, Input } from '../../components/ui/Input';

interface SharedProps {
    status?: string | null;
    [key: string]: unknown;
}

export default function ForgotPassword() {
    const { status } = usePage<SharedProps>().props;
    const { data, setData, post, processing, errors } = useForm({ email: '' });

    function submit(event: React.FormEvent) {
        event.preventDefault();
        post('/forgot-password');
    }

    return (
        <AuthLayout
            eyebrow="Account recovery"
            title="Reset your password"
            description="Enter the email address on your account. If it exists, we will send a single-use link that expires in 60 minutes."
            footer={
                <p>
                    Remembered it?{' '}
                    <Link href="/login" className="font-medium text-foreground hover:text-primary">
                        Back to sign in
                    </Link>
                </p>
            }
        >
            <Head title="Forgot password · PAAN" />

            {status && (
                <div
                    role="status"
                    className="mb-5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-700 dark:text-emerald-300"
                >
                    {status}
                </div>
            )}

            <form className="space-y-5" onSubmit={submit} noValidate>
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

                <Button type="submit" size="lg" disabled={processing} className="w-full">
                    {processing ? 'Sending…' : 'Send reset link'}
                    {!processing && <ArrowRight />}
                </Button>
            </form>
        </AuthLayout>
    );
}
