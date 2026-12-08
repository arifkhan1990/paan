import type { ButtonHTMLAttributes } from 'react';

import { cn } from '../../lib/utils';

type Variant = 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger' | 'white' | 'link';
type Size = 'sm' | 'md' | 'lg' | 'icon';

const base =
    'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg font-medium transition-colors ' +
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/60 focus-visible:ring-offset-2 ' +
    'focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50 ' +
    '[&_svg]:size-4 [&_svg]:shrink-0';

const variants: Record<Variant, string> = {
    primary: 'bg-primary text-primary-foreground shadow-xs hover:bg-primary/90',
    secondary: 'bg-muted text-foreground hover:bg-muted/70',
    outline: 'border border-border bg-card text-foreground shadow-xs hover:bg-muted/60',
    ghost: 'text-muted-foreground hover:bg-muted hover:text-foreground',
    danger: 'bg-danger text-danger-foreground shadow-xs hover:opacity-90',
    white: 'bg-white text-primary shadow-xs hover:bg-white/90',
    link: 'text-primary underline-offset-4 hover:underline',
};

const sizes: Record<Size, string> = {
    sm: 'h-9 px-3 text-[13px]',
    md: 'h-10 px-4 text-sm',
    lg: 'h-11 px-5 text-sm',
    icon: 'size-9',
};

export function buttonStyles({
    variant = 'primary',
    size = 'md',
    className,
}: {
    variant?: Variant;
    size?: Size;
    className?: string;
} = {}): string {
    return cn(base, variants[variant], sizes[size], className);
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant;
    size?: Size;
}

export default function Button({
    variant = 'primary',
    size = 'md',
    className,
    type = 'button',
    ...props
}: ButtonProps) {
    return <button type={type} className={buttonStyles({ variant, size, className })} {...props} />;
}
