import { ClipboardDocumentIcon } from '@heroicons/react/16/solid';
import { Form, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Invitation, InvitationStatus } from '@/types';

type InvitationLink = { email: string; url: string };

type PendingAction = { kind: 'expire' | 'delete'; invitation: Invitation };

const statusColors: Record<InvitationStatus, 'lime' | 'zinc' | 'amber'> = {
    pending: 'amber',
    accepted: 'lime',
    expired: 'zinc',
};

const statusLabels: Record<InvitationStatus, string> = {
    pending: 'Pending',
    accepted: 'Accepted',
    expired: 'Expired',
};

function formatDate(value: string): string {
    return new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

function isInvitationLink(value: unknown): value is InvitationLink {
    return typeof value === 'object' && value !== null && 'url' in value && 'email' in value;
}

function NewInvitationLink({ link }: { link: InvitationLink }) {
    const [copied, setCopied] = useState(false);

    async function copy() {
        await navigator.clipboard.writeText(link.url);
        setCopied(true);
    }

    return (
        <div className="mb-8 rounded-lg border border-emerald-200 bg-emerald-50 p-4 dark:border-emerald-500/30 dark:bg-emerald-500/10">
            <Subheading>Invitation created for {link.email}</Subheading>
            <Text className="mt-1">Send this link to the player. It is shown only once and expires in 7 days.</Text>
            <div className="mt-3 flex gap-2">
                <Input
                    readOnly
                    value={link.url}
                    aria-label="Invitation link"
                    onFocus={(e) => e.currentTarget.select()}
                />
                <Button onClick={copy} className="shrink-0">
                    <ClipboardDocumentIcon />
                    {copied ? 'Copied' : 'Copy link'}
                </Button>
            </div>
        </div>
    );
}

export default function Index({ invitations }: { invitations: Invitation[] }) {
    const page = usePage();
    const link = page.flash?.invitationLink;
    const [pending, setPending] = useState<PendingAction | null>(null);
    const [confirming, setConfirming] = useState(false);

    function ask(action: PendingAction) {
        setPending(action);
        setConfirming(true);
    }

    function confirm() {
        if (!pending) {
            return;
        }
        const options = { preserveScroll: true, onFinish: () => setConfirming(false) };
        if (pending.kind === 'expire') {
            router.post(`/admin/invitations/${pending.invitation.id}/expiration`, {}, options);
        } else {
            router.delete(`/admin/invitations/${pending.invitation.id}`, options);
        }
    }

    return (
        <AppLayout title="Invitations">
            {isInvitationLink(link) && <NewInvitationLink key={link.url} link={link} />}

            <section className="mb-10">
                <Subheading>Invite a player</Subheading>
                <Text className="mt-1">
                    Create a single-use registration link. The player must enter this email address to accept it.
                </Text>
                <Form
                    action="/admin/invitations"
                    method="post"
                    resetOnSuccess
                    className="mt-4 flex max-w-xl flex-wrap items-start gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field className="min-w-64 flex-1">
                                <Label className="sr-only">Email</Label>
                                <Input
                                    type="email"
                                    name="email"
                                    required
                                    placeholder="player@example.com"
                                    invalid={!!errors.email}
                                />
                                {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                            </Field>
                            <Button type="submit" disabled={processing}>
                                {processing ? 'Creating…' : 'Create invitation'}
                            </Button>
                        </>
                    )}
                </Form>
            </section>

            <Table>
                <TableHead>
                    <TableRow>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Status</TableHeader>
                        <TableHeader>Invited by</TableHeader>
                        <TableHeader>Expires</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {invitations.length === 0 ? (
                        <TableRow>
                            <TableCell colSpan={5} className="text-center text-zinc-500 dark:text-zinc-400">
                                No invitations yet.
                            </TableCell>
                        </TableRow>
                    ) : (
                        invitations.map((invitation) => (
                            <TableRow key={invitation.id}>
                                <TableCell className="font-medium">{invitation.email}</TableCell>
                                <TableCell>
                                    <Badge color={statusColors[invitation.status]}>
                                        {statusLabels[invitation.status]}
                                    </Badge>
                                </TableCell>
                                <TableCell className="text-zinc-500 dark:text-zinc-400">
                                    {invitation.inviter?.name ?? '—'}
                                </TableCell>
                                <TableCell className="text-zinc-500 dark:text-zinc-400">
                                    {invitation.status === 'accepted' && invitation.accepted_at
                                        ? `Accepted ${formatDate(invitation.accepted_at)}`
                                        : formatDate(invitation.expires_at)}
                                </TableCell>
                                <TableCell>
                                    <div className="flex justify-end gap-2">
                                        {invitation.status === 'pending' && (
                                            <Button outline onClick={() => ask({ kind: 'expire', invitation })}>
                                                Expire
                                            </Button>
                                        )}
                                        <Button plain onClick={() => ask({ kind: 'delete', invitation })}>
                                            Delete
                                        </Button>
                                    </div>
                                </TableCell>
                            </TableRow>
                        ))
                    )}
                </TableBody>
            </Table>

            <Alert open={confirming} onClose={() => setConfirming(false)}>
                <AlertTitle>
                    {pending?.kind === 'expire' ? 'Expire this invitation?' : 'Delete this invitation?'}
                </AlertTitle>
                <AlertDescription>
                    {pending?.kind === 'expire'
                        ? `The link sent to ${pending.invitation.email} will stop working immediately.`
                        : `The invitation for ${pending?.invitation.email} will be removed and its link will stop working.`}
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setConfirming(false)}>
                        Cancel
                    </Button>
                    <Button color="red" onClick={confirm}>
                        {pending?.kind === 'expire' ? 'Expire' : 'Delete'}
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
