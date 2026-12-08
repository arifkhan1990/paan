import Brand from '../components/Brand';
import { buttonStyles } from '../components/ui/Button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-background px-6">
            <div className="pointer-events-none absolute inset-0 bg-grid" aria-hidden />
            <div
                className="pointer-events-none absolute -top-24 left-1/2 h-[360px] w-[640px] -translate-x-1/2 rounded-full bg-emerald-500/10 blur-3xl"
                aria-hidden
            />

            <main className="relative w-full max-w-md text-center">
                <div className="flex justify-center">
                    <Brand />
                </div>

                <p className="mt-12 font-display text-7xl leading-none text-primary">{error.status}</p>
                <h1 className="mt-3 text-xl font-semibold tracking-tight">Something went off course</h1>
                <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{error.message}</p>

                <div className="mt-7 flex flex-wrap justify-center gap-2">
                    <a href="/" className={buttonStyles()}>
                        Back to home
                    </a>
                    <a href="/dashboard" className={buttonStyles({ variant: 'outline' })}>
                        Member portal
                    </a>
                </div>

                <p className="mt-10 text-xs text-muted-foreground">
                    If this keeps happening, contact the platform team and include the status code above.
                </p>
            </main>
        </div>
    );
}
