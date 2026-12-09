import { Link } from '@inertiajs/react';

import { cn } from '../lib/utils';

interface BrandProps {
    inverted?: boolean;
    className?: string;
    compact?: boolean;
}

export default function Brand({ inverted = false, className, compact = false }: BrandProps) {
    return (
        <Link href="/" className={cn('group inline-flex items-center gap-3', className)} aria-label="PAAN home">
            <img
                src="/media/brand/paan-mark.png"
                alt=""
                width={36}
                height={36}
                className={cn(
                    'size-9 shrink-0 object-contain',
                    inverted
                        ? 'drop-shadow-[0_1px_2px_rgba(0,0,0,0.45)]'
                        : 'drop-shadow-[0_1px_1px_rgba(15,23,42,0.18)]',
                )}
            />
            <span className="min-w-0 leading-tight">
                <span
                    className={cn(
                        'block text-[15px] font-semibold tracking-tight',
                        inverted ? 'text-sidebar-foreground' : 'text-foreground',
                    )}
                >
                    PAAN
                </span>
                {!compact && (
                    <span
                        className={cn(
                            'block truncate text-[11px]',
                            inverted ? 'text-sidebar-muted' : 'text-muted-foreground',
                        )}
                    >
                        Primeasia Alumni Network
                    </span>
                )}
            </span>
        </Link>
    );
}
