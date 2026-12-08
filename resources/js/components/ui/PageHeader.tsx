import type { ReactNode } from 'react';

import { cn } from '../../lib/utils';

interface PageHeaderProps {
    title: string;
    description?: string;
    eyebrow?: string;
    actions?: ReactNode;
    className?: string;
}

export default function PageHeader({ title, description, eyebrow, actions, className }: PageHeaderProps) {
    return (
        <header className={cn('flex flex-wrap items-end justify-between gap-4', className)}>
            <div className="min-w-0 space-y-1.5">
                {eyebrow && <p className="text-xs font-semibold uppercase tracking-[0.16em] text-primary">{eyebrow}</p>}
                <h1 className="text-2xl font-semibold tracking-tight sm:text-[28px]">{title}</h1>
                {description && <p className="max-w-2xl text-sm text-muted-foreground">{description}</p>}
            </div>
            {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
        </header>
    );
}

interface EmptyStateProps {
    icon?: ReactNode;
    title: string;
    description?: string;
    action?: ReactNode;
    className?: string;
}

export function EmptyState({ icon, title, description, action, className }: EmptyStateProps) {
    return (
        <div
            className={cn(
                'flex flex-col items-center justify-center rounded-xl border border-dashed border-border bg-card/50 px-6 py-14 text-center',
                className,
            )}
        >
            {icon && (
                <span className="mb-4 grid size-11 place-items-center rounded-full bg-muted text-muted-foreground [&_svg]:size-5">
                    {icon}
                </span>
            )}
            <p className="font-medium">{title}</p>
            {description && <p className="mt-1 max-w-sm text-sm text-muted-foreground">{description}</p>}
            {action && <div className="mt-5">{action}</div>}
        </div>
    );
}
