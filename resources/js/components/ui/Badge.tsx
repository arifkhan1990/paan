import type { HTMLAttributes } from 'react';

import { cn } from '../../lib/utils';

type Variant = 'brand' | 'neutral' | 'success' | 'warning' | 'danger' | 'outline';

const variants: Record<Variant, string> = {
    brand: 'bg-primary-muted text-primary',
    neutral: 'bg-muted text-muted-foreground',
    success: 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300',
    warning: 'bg-amber-500/12 text-amber-700 dark:text-amber-300',
    danger: 'bg-rose-500/12 text-rose-700 dark:text-rose-300',
    outline: 'border border-border text-muted-foreground',
};

interface BadgeProps extends HTMLAttributes<HTMLSpanElement> {
    variant?: Variant;
}

export default function Badge({ variant = 'neutral', className, ...props }: BadgeProps) {
    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
                variants[variant],
                className,
            )}
            {...props}
        />
    );
}
