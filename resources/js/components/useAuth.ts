import { usePage } from '@inertiajs/react';

export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

type SharedProps = {
    auth?: { user: AuthUser | null };
} & Record<string, unknown>;

export function useAuth(): AuthUser | null {
    return usePage<SharedProps>().props.auth?.user ?? null;
}
