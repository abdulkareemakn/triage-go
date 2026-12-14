import { Head, Link, router, useForm, usePage } from '@inertiajs/react';

import AppLayout from '../../components/AppLayout';
import { Confidence, PriorityBadge, StatusBadge } from '../../components/Badges';
import type { Audit, Candidate, Issue, Signal } from '../../types';
import { formatDate } from '../../types';

interface Props {
    candidate: Candidate;
    signal: Signal;
    audits: Audit[];
    issue: Issue | null;
    isPublisher: boolean;
    threshold: number;
}

export default function Show({ candidate, signal, audits, issue, isPublisher, threshold }: Props) {
    const page = usePage();
    const errors = page.props.errors as Record<string, string | undefined>;

    const editable = candidate.status === 'ready' || candidate.status === 'needs_follow_up';
    const canApprove = isPublisher && editable;
    const canPublish = isPublisher && candidate.status === 'approved';
    const needsFollowUp = candidate.needs_follow_up;

    const editForm = useForm({
        title: candidate.title,
        description: candidate.description,
        priority: candidate.priority,
        suggested_assignee: candidate.suggested_assignee ?? '',
        labels: candidate.labels.join(', '),
    });

    const answerForm = useForm({ answer: '' });
    const overrideForm = useForm({ reason: '' });
    const approveForm = useForm({ p1_confirmed: false, p1_note: '' });
    const rejectForm = useForm({ reason: '' });

    const actionError =
        errors.role ?? errors.reason ?? errors.follow_up_answer ?? errors.p1_note ?? errors.publish ?? errors.approve ?? errors.edit;

    return (
        <AppLayout>
            <Head title={candidate.title} />

            <div className="mb-4 flex items-center gap-2 text-xs text-stone-500">
                <Link href="/" className="hover:text-stone-800">
                    Queue
                </Link>
                <span>/</span>
                <span>Candidate #{candidate.id}</span>
            </div>

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <div className="flex items-center gap-2">
                        <PriorityBadge priority={candidate.priority} />
                        <StatusBadge status={candidate.status} />
                        <span className="text-xs text-stone-500">
                            Confidence <Confidence value={candidate.confidence} /> · threshold{' '}
                            {Math.round(threshold * 100)}%
                        </span>
                    </div>
                    <h1 className="mt-2 max-w-3xl text-2xl font-semibold">{candidate.title}</h1>
                    <p className="mt-1 text-xs text-stone-500">
                        From {signal.source_type} · {signal.provenance} · received {formatDate(signal.received_at)}
                    </p>
                </div>

                {candidate.issue_url && (
                    <a
                        href={candidate.issue_url}
                        target="_blank"
                        rel="noreferrer"
                        className="rounded-md border border-violet-300 bg-violet-50 px-3 py-2 text-sm font-medium text-violet-900 hover:bg-violet-100"
                    >
                        View GitHub issue
                    </a>
                )}
            </div>

            {actionError && (
                <div className="mt-4 rounded-lg border border-rose-300 bg-rose-50 px-4 py-3 text-sm text-rose-900">
                    {actionError}
                </div>
            )}

            <div className="mt-6 grid gap-6 lg:grid-cols-[1fr_380px]">
                <div className="space-y-6">
                    <section className="rounded-xl border border-stone-200 bg-white p-6">
                        <div className="flex items-center justify-between">
                            <h2 className="text-sm font-semibold">Proposed candidate</h2>
                            {!editable && <span className="text-xs text-stone-400">Fields are locked after a decision</span>}
                        </div>

                        <form
                            onSubmit={(event) => {
                                event.preventDefault();
                                editForm.patch(`/candidates/${candidate.id}`);
                            }}
                            className="mt-4 space-y-4"
                        >
                            <div>
                                <label htmlFor="title" className="text-xs font-medium text-stone-600">
                                    Title
                                </label>
                                <input
                                    id="title"
                                    disabled={!editable}
                                    value={editForm.data.title}
                                    onChange={(event) => editForm.setData('title', event.target.value)}
                                    className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm disabled:bg-stone-100"
                                />
                                {errors.title && <p className="mt-1 text-xs text-rose-600">{errors.title}</p>}
                            </div>

                            <div>
                                <label htmlFor="description" className="text-xs font-medium text-stone-600">
                                    Description
                                </label>
                                <textarea
                                    id="description"
                                    rows={6}
                                    disabled={!editable}
                                    value={editForm.data.description}
                                    onChange={(event) => editForm.setData('description', event.target.value)}
                                    className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm disabled:bg-stone-100"
                                />
                                {errors.description && <p className="mt-1 text-xs text-rose-600">{errors.description}</p>}
                            </div>

                            <div className="grid gap-4 sm:grid-cols-3">
                                <div>
                                    <label htmlFor="priority" className="text-xs font-medium text-stone-600">
                                        Priority
                                    </label>
                                    <select
                                        id="priority"
                                        disabled={!editable}
                                        value={editForm.data.priority}
                                        onChange={(event) =>
                                            editForm.setData('priority', event.target.value as Candidate['priority'])
                                        }
                                        className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm disabled:bg-stone-100"
                                    >
                                        <option value="P1">P1</option>
                                        <option value="P2">P2</option>
                                        <option value="P3">P3</option>
                                    </select>
                                </div>
                                <div>
                                    <label htmlFor="assignee" className="text-xs font-medium text-stone-600">
                                        Suggested assignee
                                    </label>
                                    <input
                                        id="assignee"
                                        disabled={!editable}
                                        value={editForm.data.suggested_assignee}
                                        onChange={(event) => editForm.setData('suggested_assignee', event.target.value)}
                                        className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm disabled:bg-stone-100"
                                    />
                                </div>
                                <div>
                                    <label htmlFor="labels" className="text-xs font-medium text-stone-600">
                                        Labels
                                    </label>
                                    <input
                                        id="labels"
                                        disabled={!editable}
                                        value={editForm.data.labels}
                                        onChange={(event) => editForm.setData('labels', event.target.value)}
                                        className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm disabled:bg-stone-100"
                                    />
                                </div>
                            </div>

                            {editable && (
                                <button
                                    type="submit"
                                    disabled={editForm.processing}
                                    className="rounded-md border border-stone-300 px-3 py-1.5 text-sm font-medium hover:bg-stone-100 disabled:opacity-60"
                                >
                                    Save edits
                                </button>
                            )}
                        </form>
                    </section>

                    <section className="rounded-xl border border-stone-200 bg-white p-6">
                        <h2 className="text-sm font-semibold">Evidence used</h2>
                        <pre className="mt-3 max-h-64 overflow-auto whitespace-pre-wrap rounded-lg bg-stone-50 p-4 text-xs leading-relaxed text-stone-700">
                            {candidate.evidence}
                        </pre>
                        <details className="mt-3 text-xs text-stone-500">
                            <summary className="cursor-pointer">Original signal</summary>
                            <pre className="mt-2 whitespace-pre-wrap rounded-lg bg-stone-50 p-4 leading-relaxed">{signal.content}</pre>
                        </details>
                    </section>

                    <section className="rounded-xl border border-stone-200 bg-white p-6">
                        <h2 className="text-sm font-semibold">Audit trail</h2>
                        <p className="mt-1 text-xs text-stone-500">
                            Append-only. Every create, edit, follow-up, approve, reject, override, publish, and
                            quarantine event records the actor, time, before/after state, and correlation ID.
                        </p>
                        <ol className="mt-4 space-y-3">
                            {audits.map((audit) => (
                                <li key={audit.id} className="rounded-lg border border-stone-200 p-3">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <span className="rounded bg-stone-100 px-2 py-0.5 text-xs font-medium text-stone-700">
                                            {audit.action}
                                        </span>
                                        <span className="text-xs text-stone-500">
                                            {audit.actor_name} · {formatDate(audit.created_at)}
                                        </span>
                                    </div>
                                    <p className="mt-1 font-mono text-[11px] text-stone-400">
                                        correlation {audit.correlation_id}
                                    </p>
                                    <details className="mt-2 text-xs text-stone-600">
                                        <summary className="cursor-pointer text-stone-500">Before / after</summary>
                                        <div className="mt-2 grid gap-2 sm:grid-cols-2">
                                            <pre className="overflow-auto rounded bg-stone-50 p-2 text-[11px]">
                                                {JSON.stringify(audit.before, null, 2)}
                                            </pre>
                                            <pre className="overflow-auto rounded bg-stone-50 p-2 text-[11px]">
                                                {JSON.stringify(audit.after, null, 2)}
                                            </pre>
                                        </div>
                                    </details>
                                </li>
                            ))}
                        </ol>
                    </section>
                </div>

                <aside className="space-y-4">
                    {needsFollowUp && candidate.status !== 'published' && (
                        <section className="rounded-xl border border-amber-300 bg-amber-50 p-5">
                            <h2 className="text-sm font-semibold text-amber-950">Needs follow-up</h2>
                            <p className="mt-1 text-xs text-amber-900">{candidate.follow_up_question}</p>

                            {candidate.follow_up_answer ? (
                                <p className="mt-3 rounded bg-white p-3 text-xs text-stone-700">
                                    <span className="font-medium">Answer: </span>
                                    {candidate.follow_up_answer}
                                </p>
                            ) : (
                                <form
                                    onSubmit={(event) => {
                                        event.preventDefault();
                                        answerForm.post(`/candidates/${candidate.id}/answer`);
                                    }}
                                    className="mt-3"
                                >
                                    <textarea
                                        rows={3}
                                        value={answerForm.data.answer}
                                        onChange={(event) => answerForm.setData('answer', event.target.value)}
                                        placeholder="What did the source owner say?"
                                        className="w-full rounded-lg border border-amber-300 p-2.5 text-sm"
                                    />
                                    {errors.answer && <p className="mt-1 text-xs text-rose-600">{errors.answer}</p>}
                                    <button
                                        type="submit"
                                        disabled={answerForm.processing}
                                        className="mt-2 w-full rounded-md bg-amber-900 px-3 py-2 text-sm font-medium text-white hover:bg-amber-800 disabled:opacity-60"
                                    >
                                        Store answer as evidence
                                    </button>
                                </form>
                            )}

                            {candidate.override_reason && (
                                <p className="mt-3 rounded bg-white p-3 text-xs text-stone-700">
                                    <span className="font-medium">Override: </span>
                                    {candidate.override_reason}
                                </p>
                            )}
                        </section>
                    )}

                    <section className="rounded-xl border border-stone-200 bg-white p-5">
                        <h2 className="text-sm font-semibold">Decision</h2>
                        <p className="mt-1 text-xs text-stone-500">
                            Approval is Publisher-only. A rejection needs a written reason. A P1 needs a confirmation
                            and a note.
                        </p>

                        {canApprove ? (
                            <form
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    approveForm.post(`/candidates/${candidate.id}/approve`);
                                }}
                                className="mt-4 space-y-3"
                            >
                                {candidate.priority === 'P1' && (
                                    <>
                                        <label className="flex items-start gap-2 text-xs text-stone-700">
                                            <input
                                                type="checkbox"
                                                checked={approveForm.data.p1_confirmed}
                                                onChange={(event) => approveForm.setData('p1_confirmed', event.target.checked)}
                                                className="mt-0.5"
                                            />
                                            I confirm this is a P1 incident.
                                        </label>
                                        <textarea
                                            rows={3}
                                            value={approveForm.data.p1_note}
                                            onChange={(event) => approveForm.setData('p1_note', event.target.value)}
                                            placeholder="Written note for the P1 approval"
                                            className="w-full rounded-lg border border-stone-300 p-2.5 text-sm"
                                        />
                                    </>
                                )}
                                <button
                                    type="submit"
                                    disabled={approveForm.processing}
                                    className="w-full rounded-md bg-emerald-700 px-3 py-2 text-sm font-medium text-white hover:bg-emerald-600 disabled:opacity-60"
                                >
                                    Approve candidate
                                </button>
                            </form>
                        ) : (
                            <p className="mt-4 rounded-lg bg-stone-50 p-3 text-xs text-stone-500">
                                {isPublisher
                                    ? 'This candidate is no longer waiting for approval.'
                                    : 'Only a Publisher can approve. Switch role in the header to Pat Publisher.'}
                            </p>
                        )}

                        {canPublish && (
                            <button
                                type="button"
                                onClick={() => router.post(`/candidates/${candidate.id}/publish`)}
                                className="mt-3 w-full rounded-md bg-stone-900 px-3 py-2 text-sm font-medium text-white hover:bg-stone-700"
                            >
                                Publish to GitHub
                            </button>
                        )}

                        {candidate.status === 'approved' && !isPublisher && (
                            <p className="mt-3 rounded-lg bg-stone-50 p-3 text-xs text-stone-500">
                                Approved and waiting for a Publisher to publish.
                            </p>
                        )}

                        {candidate.status !== 'published' && candidate.status !== 'rejected' && (
                            <form
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    rejectForm.post(`/candidates/${candidate.id}/reject`);
                                }}
                                className="mt-4 border-t border-stone-200 pt-4"
                            >
                                <label htmlFor="reason" className="text-xs font-medium text-stone-600">
                                    Rejection reason
                                </label>
                                <textarea
                                    id="reason"
                                    rows={2}
                                    value={rejectForm.data.reason}
                                    onChange={(event) => rejectForm.setData('reason', event.target.value)}
                                    placeholder="Why should this not become a ticket?"
                                    className="mt-1 w-full rounded-lg border border-stone-300 p-2.5 text-sm"
                                />
                                <button
                                    type="submit"
                                    disabled={rejectForm.processing}
                                    className="mt-2 w-full rounded-md border border-rose-300 px-3 py-2 text-sm font-medium text-rose-700 hover:bg-rose-50 disabled:opacity-60"
                                >
                                    Reject candidate
                                </button>
                            </form>
                        )}

                        {candidate.status === 'rejected' && candidate.rejection_reason && (
                            <p className="mt-4 rounded-lg bg-rose-50 p-3 text-xs text-rose-800">
                                Rejected: {candidate.rejection_reason}
                            </p>
                        )}
                    </section>

                    {isPublisher && editable && (
                        <section className="rounded-xl border border-stone-200 bg-white p-5">
                            <h2 className="text-sm font-semibold">Publisher override</h2>
                            <p className="mt-1 text-xs text-stone-500">
                                Use this only when the follow-up cannot be answered before the decision.
                            </p>
                            <form
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    overrideForm.post(`/candidates/${candidate.id}/override`);
                                }}
                                className="mt-3"
                            >
                                <textarea
                                    rows={3}
                                    value={overrideForm.data.reason}
                                    onChange={(event) => overrideForm.setData('reason', event.target.value)}
                                    placeholder="Override reason"
                                    className="w-full rounded-lg border border-stone-300 p-2.5 text-sm"
                                />
                                <button
                                    type="submit"
                                    disabled={overrideForm.processing}
                                    className="mt-2 w-full rounded-md border border-stone-300 px-3 py-2 text-sm font-medium hover:bg-stone-100 disabled:opacity-60"
                                >
                                    Record override
                                </button>
                            </form>
                        </section>
                    )}

                    {candidate.status === 'published' && issue && (
                        <section className="rounded-xl border border-violet-200 bg-violet-50 p-5">
                            <h2 className="text-sm font-semibold text-violet-950">Published</h2>
                            <p className="mt-1 text-xs text-violet-900">
                                {issue.provider} issue {issue.external_id} · {formatDate(candidate.published_at)}
                            </p>
                            <p className="mt-2 break-all font-mono text-[11px] text-violet-800">{issue.url}</p>
                            <p className="mt-2 text-[11px] text-violet-700">
                                Marker: <code>{`<!-- triage-candidate:${candidate.id} -->`}</code>
                            </p>
                        </section>
                    )}
                </aside>
            </div>
        </AppLayout>
    );
}
