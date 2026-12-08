import type { InputHTMLAttributes, LabelHTMLAttributes, ReactNode } from 'react';

import { cn } from '../../lib/utils';

const field =
    'w-full rounded-lg border border-input bg-card px-3 py-2 text-sm text-foreground shadow-xs transition-colors ' +
    'placeholder:text-muted-foreground/70 ' +
    'focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/30 ' +
    'disabled:cursor-not-allowed disabled:opacity-60';

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return <input className={cn(field, className)} {...props} />;
}

export function Label({ className, ...props }: LabelHTMLAttributes<HTMLLabelElement>) {
    return <label className={cn('text-sm font-medium text-foreground', className)} {...props} />;
}

interface FieldProps {
    label: string;
    htmlFor: string;
    error?: string;
    hint?: string;
    children: ReactNode;
    className?: string;
}

export function Field({ label, htmlFor, error, hint, children, className }: FieldProps) {
    return (
        <div className={cn('space-y-2', className)}>
            <div className="flex items-baseline justify-between gap-3">
                <Label htmlFor={htmlFor}>{label}</Label>
                {hint && <span className="text-xs text-muted-foreground">{hint}</span>}
            </div>
            {children}
            {error && (
                <p role="alert" className="text-xs font-medium text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}

export { field as inputStyles };
