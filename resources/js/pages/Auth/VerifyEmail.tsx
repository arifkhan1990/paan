import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { BadgeCheck, Clock3, FileText, MailCheck, ShieldAlert, UploadCloud } from 'lucide-react';

import AuthLayout from '../../components/AuthLayout';
import Badge from '../../components/ui/Badge';
import Button from '../../components/ui/Button';
import { humanize } from '../../lib/utils';

interface Evidence {
    id: string;
    kind: string;
    original_filename: string;
    size_bytes: number;
    created_at: string;
}

interface Props {
    email: string;
    verified: boolean;
    has_case: boolean;
    case_status?: string | null;
    case_id?: string | null;
    evidence?: Evidence[] | null;
    membership?: string | null;
    has_membership: boolean;
}

interface SharedProps {
    status?: string | null;
    [key: string]: unknown;
}

const openStatuses = ['draft', 'rejected', 'appealed', 'resubmitted'];
const submittableStatuses = ['draft', 'resubmitted'];

export default function VerifyEmail({
    email,
    verified,
    has_case,
    case_status,
    case_id,
    evidence,
    membership,
    has_membership,
}: Props) {
    const { status } = usePage<SharedProps>().props;
    const starter = useForm({});
    const submitter = useForm({});
    const upload = useForm<{ kind: string; file: File | null }>({
        kind: 'academic_record',
        file: null,
    });

    const activeMember = has_membership && membership === 'active';
    const canUpload = has_case && openStatuses.includes(case_status ?? '');
    const canSubmit = has_case && submittableStatuses.includes(case_status ?? '') && (evidence?.length ?? 0) > 0;

    return (
        <AuthLayout
            eyebrow="Membership status"
            title={
                activeMember ? 'Your membership is active' : verified ? 'Verification in progress' : 'Verify your email'
            }
            description={
                activeMember
                    ? 'You have full access to the member portal and the alumni directory.'
                    : 'Membership is granted only after the association verifies your academic record. Use this page to track each step.'
            }
            footer={
                <p>
                    Signed in as <span className="font-medium text-foreground">{email}</span>.{' '}
                    <Link href="/contact" className="font-medium text-foreground hover:text-primary">
                        Contact the membership office
                    </Link>
                </p>
            }
        >
            <Head title="Verification · PAAN" />

            {status && (
                <div
                    role="status"
                    className="mb-5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-700 dark:text-emerald-300"
                >
                    {status}
                </div>
            )}

            <ol className="space-y-4">
                <li className="flex gap-3 rounded-lg border border-border bg-card p-4">
                    <span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-full bg-muted">
                        {verified ? (
                            <MailCheck className="size-4 text-emerald-600" />
                        ) : (
                            <ShieldAlert className="size-4 text-amber-600" />
                        )}
                    </span>
                    <div className="min-w-0">
                        <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                            Email address
                            <Badge variant={verified ? 'success' : 'warning'}>
                                {verified ? 'Verified' : 'Pending'}
                            </Badge>
                        </p>
                        <p className="mt-1 break-all text-xs text-muted-foreground">{email}</p>
                        {!verified && (
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                className="mt-3"
                                disabled={starter.processing}
                                onClick={() => starter.post('/verification/resend')}
                            >
                                {starter.processing ? 'Sending…' : 'Resend verification link'}
                            </Button>
                        )}
                    </div>
                </li>

                <li className="flex gap-3 rounded-lg border border-border bg-card p-4">
                    <span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-full bg-muted">
                        {has_case ? (
                            <Clock3 className="size-4 text-primary" />
                        ) : (
                            <ShieldAlert className="size-4 text-muted-foreground" />
                        )}
                    </span>
                    <div className="min-w-0 flex-1">
                        <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                            Alumni verification
                            <Badge variant={has_case ? 'brand' : 'neutral'}>
                                {has_case ? humanize(case_status) : 'Not started'}
                            </Badge>
                        </p>
                        <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                            {has_case
                                ? 'Upload a student ID, transcript, or certificate. The membership office reviews the documents before approving membership.'
                                : 'Start a verification case to submit your academic details and supporting documents.'}
                        </p>

                        {!has_case && (
                            <Button
                                type="button"
                                size="sm"
                                className="mt-3"
                                disabled={starter.processing}
                                onClick={() => starter.post('/verification/cases')}
                            >
                                {starter.processing ? 'Starting…' : 'Start verification'}
                            </Button>
                        )}

                        {has_case && (evidence?.length ?? 0) > 0 && (
                            <ul className="mt-3 space-y-2">
                                {evidence?.map((document) => (
                                    <li
                                        key={document.id}
                                        className="flex items-center gap-2 rounded-md border border-border bg-muted/40 px-3 py-2 text-xs"
                                    >
                                        <FileText className="size-3.5 shrink-0 text-primary" />
                                        <span className="min-w-0 flex-1 truncate">{document.original_filename}</span>
                                        <span className="shrink-0 text-muted-foreground">
                                            {humanize(document.kind)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}

                        {canUpload && case_id && (
                            <form
                                className="mt-4 space-y-3 rounded-lg border border-dashed border-border p-3"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    upload.post(`/verification/cases/${case_id}/evidence`, {
                                        forceFormData: true,
                                        preserveScroll: true,
                                    });
                                }}
                            >
                                <div className="flex items-center gap-2 text-xs font-medium">
                                    <UploadCloud className="size-3.5 text-primary" /> Add a supporting document
                                </div>

                                <div className="grid gap-2 sm:grid-cols-[1fr_auto]">
                                    <select
                                        value={upload.data.kind}
                                        onChange={(event) => upload.setData('kind', event.target.value)}
                                        aria-label="Document type"
                                        className="h-9 rounded-lg border border-input bg-card px-2 text-xs text-foreground shadow-xs focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/30"
                                    >
                                        <option value="academic_record">Academic record</option>
                                        <option value="certificate">Certificate</option>
                                        <option value="transcript">Transcript</option>
                                        <option value="student_id">Student ID</option>
                                        <option value="other">Other</option>
                                    </select>

                                    <input
                                        type="file"
                                        accept="application/pdf,image/*"
                                        onChange={(event) => upload.setData('file', event.target.files?.[0] ?? null)}
                                        aria-label="Supporting document"
                                        className="h-9 min-w-0 rounded-lg border border-input bg-card px-2 py-1.5 text-xs text-muted-foreground file:mr-2 file:rounded-md file:border-0 file:bg-muted file:px-2 file:py-1 file:text-xs file:font-medium file:text-foreground"
                                        required
                                    />
                                </div>

                                {upload.progress && (
                                    <p className="text-xs text-muted-foreground">
                                        Uploading… {upload.progress.percentage ?? 0}%
                                    </p>
                                )}
                                {upload.errors.file && (
                                    <p className="text-xs font-medium text-danger">{upload.errors.file}</p>
                                )}
                                {upload.errors.kind && (
                                    <p className="text-xs font-medium text-danger">{upload.errors.kind}</p>
                                )}

                                <Button type="submit" size="sm" disabled={upload.processing || !upload.data.file}>
                                    {upload.processing ? 'Uploading…' : 'Upload document'}
                                </Button>
                            </form>
                        )}

                        {canSubmit && case_id && (
                            <Button
                                type="button"
                                size="sm"
                                className="mt-3"
                                disabled={submitter.processing}
                                onClick={() => submitter.post(`/verification/cases/${case_id}/submit`)}
                            >
                                {submitter.processing ? 'Submitting…' : 'Submit case for review'}
                            </Button>
                        )}

                        {has_case && (case_status === 'submitted' || case_status === 'under_review') && (
                            <p className="mt-3 text-xs text-muted-foreground">
                                Your documents are with the membership office. You will be notified when a decision is
                                made.
                            </p>
                        )}
                        {case_status === 'rejected' && (
                            <p className="mt-3 text-xs text-muted-foreground">
                                Add any requested documents and submit the case again, or contact the membership office
                                for details.
                            </p>
                        )}
                    </div>
                </li>

                <li className="flex gap-3 rounded-lg border border-border bg-card p-4">
                    <span className="mt-0.5 grid size-8 shrink-0 place-items-center rounded-full bg-muted">
                        <BadgeCheck className="size-4 text-primary" />
                    </span>
                    <div className="min-w-0">
                        <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
                            Membership
                            <Badge variant={activeMember ? 'success' : 'neutral'}>
                                {has_membership ? humanize(membership) : 'Not issued'}
                            </Badge>
                        </p>
                        <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                            {activeMember
                                ? 'Your Alumni ID and digital membership card are available in the member portal.'
                                : 'Activated automatically when the association approves your verification case.'}
                        </p>
                        {activeMember && (
                            <Link
                                href="/dashboard"
                                className="mt-3 inline-flex text-xs font-medium text-primary hover:underline"
                            >
                                Go to the member portal
                            </Link>
                        )}
                    </div>
                </li>
            </ol>
        </AuthLayout>
    );
}
