export interface AuthUser {
    id: number;
    name: string;
    role: 'reviewer' | 'publisher';
}

export interface Auth {
    user: AuthUser;
}

export interface Candidate {
    id: number;
    signal_id: number;
    tenant_id: string;
    title: string;
    description: string;
    priority: 'P1' | 'P2' | 'P3';
    evidence: string;
    confidence: number;
    suggested_assignee: string | null;
    labels: string[];
    status: 'needs_follow_up' | 'ready' | 'approved' | 'rejected' | 'published';
    needs_follow_up: boolean;
    follow_up_question: string | null;
    follow_up_answer: string | null;
    override_reason: string | null;
    approved_by: number | null;
    approved_at: string | null;
    p1_confirmed: boolean;
    p1_note: string | null;
    rejected_by: number | null;
    rejected_at: string | null;
    rejection_reason: string | null;
    published_at: string | null;
    issue_url: string | null;
    created_at: string;
    updated_at: string;
}

export interface Signal {
    id: number;
    tenant_id: string;
    source_type: string;
    provenance: string;
    content_hash: string;
    content: string;
    received_at: string;
    created_at: string;
    updated_at: string;
}

export interface Audit {
    id: number;
    tenant_id: string;
    correlation_id: string;
    action: string;
    actor_name: string;
    actor_id: number | null;
    candidate_id: number | null;
    signal_id: number | null;
    before: Record<string, unknown>;
    after: Record<string, unknown>;
    created_at: string;
}

export interface Issue {
    id: number;
    candidate_id: number;
    provider: string;
    external_id: string;
    url: string;
}

export interface Quarantine {
    id: number;
    tenant_id: string;
    signal_id: number;
    reason: string;
    raw_output: string;
    created_at: string;
}

export interface FixtureSummary {
    key: string;
    label: string;
    summary: string;
    source_type: string;
}

export function formatDate(value: string | null): string {
    if (!value) {
        return '—';
    }

    return new Date(value).toLocaleString(undefined, {
        dateStyle: 'medium',
        timeStyle: 'short',
    });
}
