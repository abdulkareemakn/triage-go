import { Head, router, useForm, usePage } from '@inertiajs/react';

import AppLayout from '../../components/AppLayout';
import type { FixtureSummary } from '../../types';

interface Props {
    fixtures: FixtureSummary[];
}

export default function Create({ fixtures }: Props) {
    const page = usePage();
    const errors = page.props.errors as Record<string, string | undefined>;

    const form = useForm({
        content: '',
        source_type: 'meeting_note',
        provenance: '',
    });

    return (
        <AppLayout>
            <Head title="Ingest a signal" />

            <h1 className="text-2xl font-semibold">Ingest a signal</h1>
            <p className="mt-1 max-w-2xl text-sm text-stone-500">
                Paste a meeting note or a production note. Triage stores the signal with tenant, source type,
                provenance, content hash, and received time, then asks the model for a candidate.
            </p>

            <div className="mt-6 grid gap-6 lg:grid-cols-[1fr_320px]">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post('/signals');
                    }}
                    className="rounded-xl border border-stone-200 bg-white p-6"
                >
                    <label htmlFor="content" className="text-sm font-medium">
                        Note
                    </label>
                    <textarea
                        id="content"
                        rows={12}
                        value={form.data.content}
                        onChange={(event) => form.setData('content', event.target.value)}
                        placeholder="Paste the meeting note or error report here."
                        className="mt-2 w-full rounded-lg border border-stone-300 p-3 text-sm outline-none focus:border-stone-500"
                    />
                    {errors.content && <p className="mt-1 text-xs text-rose-600">{errors.content}</p>}

                    <div className="mt-4 grid gap-4 sm:grid-cols-2">
                        <div>
                            <label htmlFor="source_type" className="text-sm font-medium">
                                Source type
                            </label>
                            <select
                                id="source_type"
                                value={form.data.source_type}
                                onChange={(event) => form.setData('source_type', event.target.value)}
                                className="mt-2 w-full rounded-lg border border-stone-300 p-2.5 text-sm"
                            >
                                <option value="meeting_note">Meeting note</option>
                                <option value="production_error">Production error</option>
                                <option value="user_feedback">User feedback</option>
                            </select>
                            {errors.source_type && <p className="mt-1 text-xs text-rose-600">{errors.source_type}</p>}
                        </div>

                        <div>
                            <label htmlFor="provenance" className="text-sm font-medium">
                                Provenance
                            </label>
                            <input
                                id="provenance"
                                value={form.data.provenance}
                                onChange={(event) => form.setData('provenance', event.target.value)}
                                placeholder="Weekly customer call, 14 Dec"
                                className="mt-2 w-full rounded-lg border border-stone-300 p-2.5 text-sm"
                            />
                            {errors.provenance && <p className="mt-1 text-xs text-rose-600">{errors.provenance}</p>}
                        </div>
                    </div>

                    <button
                        type="submit"
                        disabled={form.processing}
                        className="mt-5 rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-60"
                    >
                        Extract a candidate
                    </button>
                </form>

                <aside className="space-y-3">
                    <h2 className="text-sm font-semibold text-stone-700">Or load a fixture</h2>
                    {fixtures.map((fixture) => (
                        <button
                            key={fixture.key}
                            type="button"
                            onClick={() => router.post('/signals/fixtures', { fixture: fixture.key })}
                            className="w-full rounded-lg border border-stone-200 bg-white p-3 text-left hover:border-stone-400"
                        >
                            <span className="block text-sm font-medium">{fixture.label}</span>
                            <span className="mt-1 block text-xs text-stone-500">{fixture.summary}</span>
                        </button>
                    ))}
                    <p className="text-xs text-stone-400">
                        The mock provider reacts to the note's wording. Add <code>@@malformed@@</code> to a note to see
                        invalid model output quarantined.
                    </p>
                </aside>
            </div>
        </AppLayout>
    );
}
