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
import { StartingPosition, type Assets } from '@/components/games/StartingPosition';
import { noAutofill } from '@/components/games/noAutofill';
import AppLayout from '@/layouts/AppLayout';
import type { Game, GameMaster, GamePlayer, SharedProps, User } from '@/types';

type Account = Pick<User, 'id' | 'name'>;
type Tribe = { id: number; race: string; name: string; region: string };

type Props = {
    game: Game;
    players: GamePlayer[];
    masters: GameMaster[];
    availablePlayers?: Account[];
    availableMasters?: Account[];
    tribes?: Tribe[];
    availableTribes?: Tribe[];
    myTribe?: Tribe;
    assets?: Assets;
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

function TribeList({
    tribes,
    players,
    choose,
}: {
    tribes: Tribe[];
    players: GamePlayer[];
    choose?: (tribe: Tribe) => void;
}) {
    const assignments = new Map(players.filter((p) => p.tribe_id).map((p) => [p.tribe_id, p]));
    return (
        <section className="mt-10">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <Subheading>{choose ? 'Choose your tribe' : 'Tribe assignments'}</Subheading>
                <Text>
                    {choose
                        ? `${tribes.length} available`
                        : `${assignments.size} picked · ${tribes.length - assignments.size} available`}
                </Text>
            </div>
            {choose && (
                <Text className="mt-1">
                    {tribes.length
                        ? 'Choose a tribe to join the game. You can’t switch after confirming.'
                        : 'No tribes remain. Contact a game master.'}
                </Text>
            )}
            {!!tribes.length && (
                <ul className="mt-4 max-h-[55vh] divide-y divide-zinc-950/10 overflow-y-auto rounded-xl border border-zinc-950/10 px-4 text-sm dark:divide-white/10 dark:border-white/10">
                    {tribes.map((t) => {
                        const player = assignments.get(t.id);
                        return (
                            <li key={t.id} className="flex items-center justify-between gap-3 py-3">
                                <div className="grid min-w-0 gap-1 md:flex-1 md:grid-cols-[7rem_1fr_1fr] md:items-center md:gap-3">
                                    <span className="text-zinc-500 dark:text-zinc-400">{t.race}</span>
                                    <span className="font-medium text-zinc-950 dark:text-white">{t.name}</span>
                                    <span className="text-zinc-600 dark:text-zinc-400">{t.region}</span>
                                </div>
                                {choose ? (
                                    <Button outline aria-label={`Choose ${t.name}`} onClick={() => choose(t)}>
                                        Choose
                                    </Button>
                                ) : (
                                    <div className="w-1/4 text-right wrap-anywhere">
                                        {player ? (
                                            `${player.name} (#${player.user_id})`
                                        ) : (
                                            <Badge color="lime">Available</Badge>
                                        )}
                                    </div>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}
        </section>
    );
}

export default function Show({
    game,
    players,
    masters,
    availablePlayers,
    availableMasters,
    tribes,
    availableTribes,
    myTribe,
    assets,
    can,
}: Props) {
    const { auth, errors } = usePage<SharedProps>().props;
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const [confirmation, setConfirmation] = useState<{
        title: string;
        description: string;
        label: string;
        url: string;
        tribe?: Tribe;
        remove?: boolean;
    } | null>(null);
    const [busy, setBusy] = useState(false);
    const mine = players.find((p) => p.user_id === auth.user?.id);
    function confirm() {
        if (!confirmation || busy) return;
        const { url, remove, tribe } = confirmation;
        setBusy(true);
        router.visit(url, {
            method: remove ? 'delete' : 'post',
            data: tribe ? { tribe_id: tribe.id, confirmed: true } : {},
            preserveScroll: !!remove,
            onFinish: () => {
                setBusy(false);
                setConfirmation(null);
            },
        });
    }
    const activePlayers = players.filter((p) => p.status === 'active');
    const waiting = activePlayers.filter((p) => !p.tribe_id);

    function setStatus(player: GamePlayer, status: GamePlayer['status']) {
        router.patch(`/games/${game.id}/players/${player.id}`, { status }, { preserveScroll: true });
    }

    return (
        <AppLayout>
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0">
                    <Heading>{game.name}</Heading>
                    {game.started_at && (
                        <Badge color="lime" className="mt-2">
                            In progress
                        </Badge>
                    )}
                    {game.description && <Text className="mt-2 max-w-2xl whitespace-pre-line">{game.description}</Text>}
                </div>
                {can.manage && (
                    <div className="flex flex-wrap gap-2">
                        {can.administer && <Button href={`/games/${game.id}/map`}>View map</Button>}
                        {!game.started_at && (
                            <Button
                                disabled={waiting.length > 0}
                                onClick={() =>
                                    setConfirmation({
                                        title: `Start ${game.name}?`,
                                        description:
                                            'Once the game starts, you can no longer remove players or clear their tribes. This cannot be undone.',
                                        label: 'Start game',
                                        url: `/games/${game.id}/start`,
                                    })
                                }
                            >
                                Start game
                            </Button>
                        )}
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

            {can.manage && !game.started_at && waiting.length > 0 && (
                <Text className="mt-4 wrap-anywhere" role="status">
                    Waiting for {waiting.map((p) => p.name).join(', ')} to choose a tribe before the game can start.
                </Text>
            )}
            {errors.tribe_id && (
                <p role="alert" className="mt-4 text-sm text-red-600 dark:text-red-400">
                    {errors.tribe_id}
                </p>
            )}
            {myTribe && (
                <section className="mt-10">
                    <Subheading>Your tribe: {myTribe.name}</Subheading>
                    <Text>
                        {myTribe.race} · {myTribe.region}
                    </Text>
                </section>
            )}
            {assets && <StartingPosition gameId={game.id} assets={assets} />}
            {availableTribes && mine && (
                <TribeList
                    tribes={availableTribes}
                    players={players}
                    choose={(tribe) =>
                        setConfirmation({
                            title: `Choose ${tribe.name}?`,
                            description: `${tribe.race} · ${tribe.region}. You can’t change your tribe after confirming.`,
                            label: 'Confirm tribe',
                            url: `/games/${game.id}/players/${mine.id}/tribe`,
                            tribe,
                        })
                    }
                />
            )}
            <section className="mt-12" hidden={!!availableTribes && !can.manage}>
                <div className="flex items-baseline justify-between">
                    <Subheading>Players</Subheading>
                    <Text>
                        {activePlayers.length} active of {players.length}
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
                                {can.manage && <TableHeader>Tribe</TableHeader>}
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
                                            <span className="ml-2 text-xs text-zinc-500 dark:text-zinc-400">(you)</span>
                                        )}
                                    </TableCell>
                                    {can.manage && (
                                        <TableCell className="text-zinc-500 dark:text-zinc-400">
                                            {player.email}
                                        </TableCell>
                                    )}
                                    {can.manage && (
                                        <TableCell>
                                            {tribes?.find((t) => t.id === player.tribe_id)?.name ?? 'Unassigned'}
                                        </TableCell>
                                    )}
                                    <TableCell>
                                        <Badge color={player.status === 'active' ? 'lime' : 'zinc'}>
                                            {player.status === 'active' ? 'Active' : 'Inactive'}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-zinc-500 dark:text-zinc-400">
                                        {formatDate(player.joined_at)}
                                    </TableCell>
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
                                            {!game.started_at && player.tribe_id && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        setConfirmation({
                                                            title: `Clear ${player.name}’s tribe?`,
                                                            description:
                                                                'The tribe will become available and this player can choose again.',
                                                            label: 'Clear tribe',
                                                            remove: true,
                                                            url: `/games/${game.id}/players/${player.id}/tribe`,
                                                        })
                                                    }
                                                >
                                                    Clear tribe
                                                </Button>
                                            )}
                                            {!game.started_at && (
                                                <Button
                                                    plain
                                                    onClick={() =>
                                                        setConfirmation({
                                                            title: `Remove ${player.name}?`,
                                                            description:
                                                                'This removes their position from the game and releases any tribe they picked.',
                                                            label: 'Remove player',
                                                            remove: true,
                                                            url: `/games/${game.id}/players/${player.id}`,
                                                        })
                                                    }
                                                >
                                                    Remove player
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

            {tribes && <TribeList tribes={tribes} players={players} />}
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
                                    {can.manage && (
                                        <TableCell className="text-zinc-500 dark:text-zinc-400">
                                            {master.email}
                                        </TableCell>
                                    )}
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

            <Alert
                open={!!confirmation}
                onClose={() => {
                    if (!busy) setConfirmation(null);
                }}
            >
                <AlertTitle>{confirmation?.title}</AlertTitle>
                <AlertDescription>{confirmation?.description}</AlertDescription>
                <AlertActions>
                    <Button plain disabled={busy} onClick={() => setConfirmation(null)}>
                        Cancel
                    </Button>
                    <Button color={confirmation?.remove ? 'red' : 'dark/zinc'} disabled={busy} onClick={confirm}>
                        {confirmation?.label}
                    </Button>
                </AlertActions>
            </Alert>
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
