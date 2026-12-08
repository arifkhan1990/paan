export type ClassValue = string | false | null | undefined;

/** Joins conditional class names without pulling in an extra dependency. */
export function cn(...values: ClassValue[]): string {
    return values.filter(Boolean).join(' ');
}

export function initials(name?: string | null): string {
    if (!name) return 'PA';

    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) return 'PA';
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();

    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

/** Turns database enums such as `registration_open` into readable labels. */
export function humanize(value?: string | null): string {
    if (!value) return '';

    return value.replace(/[_-]+/g, ' ').replace(/\b\w/g, (character) => character.toUpperCase());
}

export function formatDate(value?: string | null, options?: Intl.DateTimeFormatOptions): string {
    if (!value) return 'To be announced';

    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'To be announced';

    return date.toLocaleDateString('en-GB', options ?? { day: 'numeric', month: 'short', year: 'numeric' });
}

export function formatDateTime(value?: string | null): string {
    if (!value) return 'To be announced';

    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'To be announced';

    return date.toLocaleString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

export function formatDay(value?: string | null): { day: string; month: string; year: string } {
    const date = value ? new Date(value) : null;
    if (!date || Number.isNaN(date.getTime())) {
        return { day: '--', month: 'TBA', year: '' };
    }

    return {
        day: date.toLocaleDateString('en-GB', { day: '2-digit' }),
        month: date.toLocaleDateString('en-GB', { month: 'short' }).toUpperCase(),
        year: date.toLocaleDateString('en-GB', { year: 'numeric' }),
    };
}

export function relativeTime(value?: string | null): string {
    if (!value) return '';

    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '';

    const seconds = Math.round((date.getTime() - Date.now()) / 1000);
    const divisions: Array<[Intl.RelativeTimeFormatUnit, number]> = [
        ['year', 60 * 60 * 24 * 365],
        ['month', 60 * 60 * 24 * 30],
        ['week', 60 * 60 * 24 * 7],
        ['day', 60 * 60 * 24],
        ['hour', 60 * 60],
        ['minute', 60],
    ];

    for (const [unit, size] of divisions) {
        if (Math.abs(seconds) >= size) {
            return new Intl.RelativeTimeFormat('en', { numeric: 'auto' }).format(Math.round(seconds / size), unit);
        }
    }

    return 'just now';
}
