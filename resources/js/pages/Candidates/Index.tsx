import { Head, Link, router } from '@inertiajs/react';

import AppLayout from '../../components/AppLayout';
import { PriorityBadge, StatusBadge } from '../../components/Badges';
import type { Candidate, Quarantine } from '../../types';
import { formatDate } from '../../types';

interface Props {
    candidates: Candidate[];
    quarantines: Quarantine[];
    stats: {
        candidates: number;
        followUp: number;
        approved: number;
        published: number;
        quarantined: number;
    };
}

export default function Index({ candidates, quarantines, stats }: Props) {
    return (
        <AppLayout>
            <Head title="Queue" />

            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold">Review queue</h1>
                    <p className="mt-1 text-sm text-stone-500">
                        AI proposes. A person decides. Nothing reaches GitHub without a Publisher approving it first.
                    </p>
                </div>
                <Link
                    href="/signals/create"
                    className="rounded-md bg-stone-900 px-3.5 py-2 text-sm font-medium text-white hover:bg-stone-700"
                >
                    Ingest a signal
                </Link>
            </div>

            <dl className="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-5">
                {[
                    ['Candidates', stats.candidates],
                    ['Needs follow-up', stats.followUp],
                    ['Approved', stats.approved],
                    ['Published', stats.published],
                    ['Quarantined', stats.quarantined],
                ].map(([label, value]) => (
                    <div key={label} className="rounded-lg border border-stone-200 bg-white p-3">
                        <dt className="text-xs text-stone-500">{label}</dt>
                        <dd className="mt-1 text-xl font-semibold">{value}</dd>
                    </div>
                ))}
            </dl>

            <section className="mt-8">
                <h2 className="text-sm font-semibold text-stone-700">Quick demo fixtures</h2>
                <p className="mt-1 text-xs text-stone-500">
                    Each note runs the same ingest path. Clear publishes cleanly, Vague lands in follow-up, and the
                    incident needs P1 confirmation and a note.
                </p>
                <div className="mt-3 flex flex-wrap gap-2">
                    {[
                        ['clear', 'Clear note'],
                        ['vague', 'Vague note'],
                        ['incident', 'P1 incident'],
                    ].map(([key, label]) => (
                        <button
                            key={key}
                            type="button"
                            onClick={() => router.post('/signals/fixtures', { fixture: key })}
                            className="rounded-md border border-stone-300 bg-white px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-100"
                        >
                            {label}
                        </button>
                    ))}
                </div>
            </section>

            <section className="mt-8 overflow-hidden rounded-xl border border-stone-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-stone-200 bg-stone-50 text-xs uppercase tracking-wide text-stone-500">
                        <tr>
                            <th className="px-4 py-3 font-medium">Candidate</th>
                            <th className="px-4 py-3 font-medium">Priority</th>
                            <th className="px-4 py-3 font-medium">Confidence</th>
                            <th className="px-4 py-3 font-medium">Status</th>
                            <th className="px-4 py-3 font-medium">Received</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-100">
                        {candidates.map((candidate) => (
                            <tr key={candidate.id} className="hover:bg-stone-50">
                                <td className="px-4 py-3">
                                    <Link href={`/candidates/${candidate.id}`} className="font-medium hover:underline">
                                        {candidate.title}
                                    </Link>
                                    <p className="mt-0.5 line-clamp-1 text-xs text-stone-500">
                                        {candidate.description}
                                    </p>
                                </td>
                                <td className="px-4 py-3">
                                    <PriorityBadge priority={candidate.priority} />
                                </td>
                                <td className="px-4 py-3 text-stone-600">{Math.round(candidate.confidence * 100)}%</td>
                                <td className="px-4 py-3">
                                    <StatusBadge status={candidate.status} />
                                </td>
                                <td className="px-4 py-3 text-xs text-stone-500">{formatDate(candidate.created_at)}</td>
                            </tr>
                        ))}
                        {candidates.length === 0 && (
                            <tr>
                                <td colSpan={5} className="px-4 py-10 text-center text-sm text-stone-500">
                                    No candidates yet. Ingest a note or load one of the fixtures above.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </section>

            {quarantines.length > 0 && (
                <section className="mt-8 rounded-xl border border-rose-200 bg-rose-50 p-5">
                    <h2 className="text-sm font-semibold text-rose-900">Quarantined model output</h2>
                    <p className="mt-1 text-xs text-rose-800">
                        Invalid output never becomes a candidate. It is kept here with the raw response for inspection.
                    </p>
                    <ul className="mt-3 space-y-3">
                        {quarantines.map((item) => (
                            <li key={item.id} className="rounded-lg border border-rose-200 bg-white p-3">
                                <p className="text-xs font-medium text-rose-900">{item.reason}</p>
                                <pre className="mt-2 overflow-x-auto rounded bg-stone-50 p-2 text-xs text-stone-700">
                                    {item.raw_output}
                                </pre>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
