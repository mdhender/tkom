import type { FormComponentRef } from '@inertiajs/core';
import { Form, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Alert, AlertActions, AlertDescription, AlertTitle } from '@/components/catalyst/alert';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import { noAutofill } from '@/components/games/noAutofill';
import AppLayout from '@/layouts/AppLayout';
import type { Game, GameMaster, GamePlayer, SharedProps, User } from '@/types';

type Account = Pick<User, 'id' | 'name'>;

type Props = {
    game: Game;
    players: GamePlayer[];
    masters: GameMaster[];
    availablePlayers?: Account[];
    availableMasters?: Account[];
    can: { manage: boolean; administer: boolean };
};

function formatDate(value: string): string {
    return new Date(value).toLocaleDateString(undefined, { dateStyle: 'medium' });
}

function AccountForm({ action, role, accounts }: { action: string; role: string; accounts: Account[] }) {
    const form = useRef<FormComponentRef>(null);

    // The form keeps its last errors until it submits again, so clear them once another action succeeds...
    useEffect(() => router.on('success', () => form.current?.clearErrors()), []);

    return (
        <Form
            ref={form}
            action={action}
            method="post"
            resetOnSuccess
            options={{ preserveScroll: true }}
            className="mt-4 flex max-w-xl flex-wrap items-start gap-3"
        >
            {({ errors, processing }) => (
                <>
                    <Field className="min-w-64 flex-1">
                        <Select
                            name="user_id"
                            aria-label={`Select a ${role}`}
                            {...noAutofill}
                            required
                            defaultValue=""
                            disabled={!accounts.length || processing}
                            invalid={!!errors.user_id}
                        >
                            <option value="" disabled>
                                {accounts.length ? `Select a ${role}` : 'No eligible accounts'}
                            </option>
                            {accounts.map((account) => (
                                <option key={account.id} value={account.id}>
                                    {account.name} (#{account.id})
                                </option>
                            ))}
                        </Select>
                        {errors.user_id && <ErrorMessage>{errors.user_id}</ErrorMessage>}
                    </Field>
                    <Button type="submit" outline disabled={!accounts.length || processing}>
                        Add {role}
                    </Button>
                </>
            )}
        </Form>
    );
}

export default function Show({ game, players, masters, availablePlayers, availableMasters, can }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const activeCount = players.filter((p) => p.status === 'active').length;

    function setStatus(player: GamePlayer, status: GamePlayer['status']) {
        router.patch(`/games/${game.id}/players/${player.id}`, { status }, { preserveScroll: true });
    }

    return (
        <AppLayout>
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0">
                    <Heading>{game.name}</Heading>
                    {game.description && <Text className="mt-2 max-w-2xl whitespace-pre-line">{game.description}</Text>}
                </div>
                {can.manage && (
                    <div className="flex flex-wrap gap-2">
                        {can.administer && <Button href={`/games/${game.id}/map`}>View map</Button>}
                        <Button outline href={`/games/${game.id}/edit`}>
                            Edit
                        </Button>
                        {can.administer && (
                            <Button color="red" onClick={() => setConfirmingDelete(true)}>
                                Delete
                            </Button>
                        )}
                    </div>
                )}
            </div>

            <section className="mt-12">
                <div className="flex items-baseline justify-between">
                    <Subheading>Players</Subheading>
                    <Text>
                        {activeCount} active of {players.length}
                    </Text>
                </div>
                {can.manage && (
                    <AccountForm action={`/games/${game.id}/players`} role="player" accounts={availablePlayers ?? []} />
                )}
                {players.length === 0 ? (
                    <Text className="mt-6">No one has a position in this game yet.</Text>
                ) : (
                    <Table className="mt-6">
                        <TableHead>
                            <TableRow>
                                <TableHeader>Name</TableHeader>
                                {can.manage && <TableHeader>Email</TableHeader>}
                                <TableHeader>Status</TableHeader>
                                <TableHeader>Joined</TableHeader>
                                {can.manage && <TableHeader className="text-right">Actions</TableHeader>}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {players.map((player) => (
                                <TableRow key={player.id}>
                                    <TableCell className="font-medium">
                                        {player.name}
                                        {player.user_id === auth.user?.id && (
                                            <span className="ml-2 text-xs text-zinc-500">(you)</span>
                                        )}
                                    </TableCell>
                                    {can.manage && <TableCell className="text-zinc-500">{player.email}</TableCell>}
                                    <TableCell>
                                        <Badge color={player.status === 'active' ? 'lime' : 'zinc'}>
                                            {player.status === 'active' ? 'Active' : 'Inactive'}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-zinc-500">{formatDate(player.joined_at)}</TableCell>
                                    {can.manage && (
                                        <TableCell className="text-right">
                                            {player.status === 'active' ? (
                                                <Button plain onClick={() => setStatus(player, 'inactive')}>
                                                    Mark inactive
                                                </Button>
                                            ) : (
                                                <Button plain onClick={() => setStatus(player, 'active')}>
                                                    Reactivate
                                                </Button>
                                            )}
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                )}
            </section>

            <section className="mt-14">
                <Subheading>Game masters</Subheading>
                <Text className="mt-1">Game masters manage this game. Administrators manage every game.</Text>
                {can.administer && (
                    <AccountForm
                        action={`/games/${game.id}/masters`}
                        role="game master"
                        accounts={availableMasters ?? []}
                    />
                )}
                {masters.length === 0 ? (
                    <Text className="mt-6">No game masters assigned.</Text>
                ) : (
                    <Table className="mt-6">
                        <TableHead>
                            <TableRow>
                                <TableHeader>Name</TableHeader>
                                {can.manage && <TableHeader>Email</TableHeader>}
                                {can.administer && <TableHeader className="text-right">Actions</TableHeader>}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {masters.map((master) => (
                                <TableRow key={master.id}>
                                    <TableCell className="font-medium">{master.name}</TableCell>
                                    {can.manage && <TableCell className="text-zinc-500">{master.email}</TableCell>}
                                    {can.administer && (
                                        <TableCell className="text-right">
                                            <Button
                                                plain
                                                onClick={() =>
                                                    router.delete(`/games/${game.id}/masters/${master.id}`, {
                                                        preserveScroll: true,
                                                    })
                                                }
                                            >
                                                Remove
                                            </Button>
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                )}
            </section>

            <Alert open={confirmingDelete} onClose={setConfirmingDelete}>
                <AlertTitle>Delete {game.name}?</AlertTitle>
                <AlertDescription>
                    This permanently deletes the game along with every player position and game master assignment in it.
                </AlertDescription>
                <AlertActions>
                    <Button plain onClick={() => setConfirmingDelete(false)}>
                        Cancel
                    </Button>
                    <Button color="red" onClick={() => router.delete(`/games/${game.id}`)}>
                        Delete game
                    </Button>
                </AlertActions>
            </Alert>
        </AppLayout>
    );
}
