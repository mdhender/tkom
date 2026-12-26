import { usePage } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Heading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import { GameRoles } from '@/components/games/GameRoles';
import AppLayout from '@/layouts/AppLayout';
import type { GameSummary, SharedProps } from '@/types';

export default function Index({ games }: { games: GameSummary[] }) {
    const { auth } = usePage<SharedProps>().props;
    const isAdmin = auth.user?.is_admin ?? false;

    return (
        <AppLayout>
            <div className="flex flex-wrap items-end justify-between gap-4">
                <Heading>Games</Heading>
                {isAdmin && <Button href="/games/create">New game</Button>}
            </div>

            {games.length === 0 ? (
                <div className="mt-8 rounded-lg border border-dashed border-zinc-300 px-6 py-12 text-center">
                    <Text>{isAdmin ? 'No games yet. Create the first one.' : 'You aren’t in any games yet.'}</Text>
                </div>
            ) : (
                <Table className="mt-8">
                    <TableHead>
                        <TableRow>
                            <TableHeader>Name</TableHeader>
                            <TableHeader>Active players</TableHeader>
                            <TableHeader>Your role</TableHeader>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {games.map((game) => (
                            <TableRow key={game.id} href={`/games/${game.id}`} title={game.name}>
                                <TableCell className="font-medium">{game.name}</TableCell>
                                <TableCell className="text-zinc-500 dark:text-zinc-400">
                                    {game.active_players_count}
                                </TableCell>
                                <TableCell>
                                    <GameRoles game={game} />
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </AppLayout>
    );
}
