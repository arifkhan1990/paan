import type { ReactNode } from 'react';

import { cn } from '../../lib/utils';

interface ProgressProps {
    value: number;
    className?: string;
    indicatorClassName?: string;
    label?: string;
}

export function Progress({ value, className, indicatorClassName, label }: ProgressProps) {
    const clamped = Math.min(100, Math.max(0, Math.round(value)));

    return (
        <div
            role="progressbar"
            aria-valuenow={clamped}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-label={label}
            className={cn('h-1.5 w-full overflow-hidden rounded-full bg-muted', className)}
        >
            <div
                className={cn('h-full rounded-full bg-primary transition-[width] duration-500', indicatorClassName)}
                style={{ width: `${clamped}%` }}
            />
        </div>
    );
}

interface StatCardProps {
    label: string;
    value: ReactNode;
    hint?: string;
    icon?: ReactNode;
    className?: string;
}

export function StatCard({ label, value, hint, icon, className }: StatCardProps) {
    return (
        <div className={cn('rounded-xl border border-border bg-card p-5 shadow-xs', className)}>
            <div className="flex items-start justify-between gap-3">
                <p className="text-sm text-muted-foreground">{label}</p>
                {icon && <span className="text-muted-foreground/70 [&_svg]:size-4">{icon}</span>}
            </div>
            <p className="mt-2 text-3xl font-semibold tracking-tight tabular-nums">{value}</p>
            {hint && <p className="mt-1 text-xs text-muted-foreground">{hint}</p>}
        </div>
    );
}
