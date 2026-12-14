import type { Candidate } from '../types';

const statusStyles: Record<Candidate['status'], string> = {
    needs_follow_up: 'bg-amber-100 text-amber-900',
    ready: 'bg-sky-100 text-sky-900',
    approved: 'bg-emerald-100 text-emerald-900',
    rejected: 'bg-rose-100 text-rose-900',
    published: 'bg-violet-100 text-violet-900',
};

const statusLabels: Record<Candidate['status'], string> = {
    needs_follow_up: 'Needs follow-up',
    ready: 'Ready for review',
    approved: 'Approved',
    rejected: 'Rejected',
    published: 'Published',
};

const priorityStyles: Record<Candidate['priority'], string> = {
    P1: 'bg-rose-600 text-white',
    P2: 'bg-orange-200 text-orange-950',
    P3: 'bg-stone-200 text-stone-700',
};

export function StatusBadge({ status }: { status: Candidate['status'] }) {
    return (
        <span className={`rounded-full px-2.5 py-1 text-xs font-medium ${statusStyles[status] ?? 'bg-stone-200'}`}>
            {statusLabels[status] ?? status}
        </span>
    );
}

export function PriorityBadge({ priority }: { priority: Candidate['priority'] }) {
    return (
        <span className={`rounded px-2 py-0.5 text-xs font-semibold ${priorityStyles[priority] ?? 'bg-stone-200'}`}>
            {priority}
        </span>
    );
}

export function Confidence({ value }: { value: number }) {
    const percent = Math.round(value * 100);
    const tone = percent >= 70 ? 'text-emerald-700' : 'text-amber-700';

    return <span className={`font-medium ${tone}`}>{percent}%</span>;
}
