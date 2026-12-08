import { cn, initials } from '../../lib/utils';

type Size = 'sm' | 'md' | 'lg' | 'xl';

const sizes: Record<Size, string> = {
    sm: 'size-8 text-[11px]',
    md: 'size-10 text-xs',
    lg: 'size-12 text-sm',
    xl: 'size-20 text-xl',
};

interface AvatarProps {
    name?: string | null;
    size?: Size;
    className?: string;
}

export default function Avatar({ name, size = 'md', className }: AvatarProps) {
    return (
        <span
            aria-hidden
            className={cn(
                'grid shrink-0 place-items-center rounded-full bg-primary-muted font-semibold text-primary ring-1 ring-primary/10',
                sizes[size],
                className,
            )}
        >
            {initials(name)}
        </span>
    );
}
