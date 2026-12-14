import { Link, router, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { Auth } from '../types';

interface Props {
    children: ReactNode;
}

const navigation = [
    { href: '/', label: 'Queue' },
    { href: '/signals/create', label: 'Ingest a signal' },
    { href: '/audit', label: 'Audit log' },
];

export default function AppLayout({ children }: Props) {
    const page = usePage();
    const auth = page.props.auth as Auth | undefined;
    const toast = (page.flash as Record<string, unknown> | undefined)?.toast;

    return (
        <div className="min-h-screen bg-stone-50 text-stone-900">
            <header className="border-b border-stone-200 bg-white">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-4">
                    <div className="flex items-center gap-6">
                        <Link href="/" className="text-lg font-semibold tracking-tight">
                            Triage
                        </Link>
                        <nav className="flex gap-4 text-sm text-stone-500">
                            {navigation.map((item) => (
                                <Link key={item.href} href={item.href} className="hover:text-stone-900">
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </div>

                    {auth && (
                        <div className="flex items-center gap-3 text-sm">
                            <span className="text-stone-500">{auth.user.name}</span>
                            <span
                                className={
                                    auth.user.role === 'publisher'
                                        ? 'rounded-full bg-emerald-100 px-2.5 py-1 text-xs font-medium text-emerald-800'
                                        : 'rounded-full bg-sky-100 px-2.5 py-1 text-xs font-medium text-sky-800'
                                }
                            >
                                {auth.user.role}
                            </span>
                            {auth.user.role === 'reviewer' ? (
                                <button
                                    type="button"
                                    onClick={() => router.post('/role', { role: 'publisher' })}
                                    className="rounded-md border border-stone-300 px-2.5 py-1 text-xs text-stone-600 hover:bg-stone-100"
                                >
                                    Switch to Publisher
                                </button>
                            ) : (
                                <button
                                    type="button"
                                    onClick={() => router.post('/role', { role: 'reviewer' })}
                                    className="rounded-md border border-stone-300 px-2.5 py-1 text-xs text-stone-600 hover:bg-stone-100"
                                >
                                    Switch to Reviewer
                                </button>
                            )}
                            <button
                                type="button"
                                onClick={() => router.delete('/role')}
                                className="text-xs text-stone-400 hover:text-stone-700"
                            >
                                Sign out
                            </button>
                        </div>
                    )}
                </div>
            </header>

            {typeof toast === 'string' && (
                <div className="border-b border-emerald-200 bg-emerald-50">
                    <p className="mx-auto max-w-6xl px-6 py-2 text-sm text-emerald-900">{toast}</p>
                </div>
            )}

            <main className="mx-auto max-w-6xl px-6 py-8">{children}</main>
        </div>
    );
}
