import { Head, Link } from '@inertiajs/react';

import AppLayout from '../../components/AppLayout';
import type { Audit } from '../../types';
import { formatDate } from '../../types';

interface Props {
    audits: Audit[];
}

export default function Index({ audits }: Props) {
    return (
        <AppLayout>
            <Head title="Audit log" />

            <h1 className="text-2xl font-semibold">Audit log</h1>
            <p className="mt-1 max-w-2xl text-sm text-stone-500">
                Append-only record of who proposed, edited, answered, approved, rejected, overrode, and published.
                Rows are never updated or deleted by the application.
            </p>

            <section className="mt-6 overflow-hidden rounded-xl border border-stone-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-stone-200 bg-stone-50 text-xs uppercase tracking-wide text-stone-500">
                        <tr>
                            <th className="px-4 py-3 font-medium">Action</th>
                            <th className="px-4 py-3 font-medium">Actor</th>
                            <th className="px-4 py-3 font-medium">Candidate</th>
                            <th className="px-4 py-3 font-medium">When</th>
                            <th className="px-4 py-3 font-medium">Correlation</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100">
                        {audits.map((audit) => (
                            <tr key={audit.id}>
                                <td className="px-4 py-3">
                                    <span className="rounded bg-stone-100 px-2 py-0.5 text-xs font-medium text-stone-700">
                                        {audit.action}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-stone-700">{audit.actor_name}</td>
                                <td className="px-4 py-3">
                                    {audit.candidate_id ? (
                                        <Link
                                            href={`/candidates/${audit.candidate_id}`}
                                            className="text-stone-700 hover:underline"
                                        >
                                            #{audit.candidate_id}
                                        </Link>
                                    ) : (
                                        <span className="text-stone-400">—</span>
                                    )}
                                </td>
                                <td className="px-4 py-3 text-xs text-stone-500">{formatDate(audit.created_at)}</td>
                                <td className="px-4 py-3 font-mono text-[11px] text-stone-400">
                                    {audit.correlation_id.slice(0, 8)}
                                </td>
                            </tr>
                        ))}
                        {audits.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-10 text-center text-sm text-stone-500">
                                    No audit records yet.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </section>
        </AppLayout>
    );
}
