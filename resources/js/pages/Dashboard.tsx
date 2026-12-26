import { usePage } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { DescriptionDetails, DescriptionList, DescriptionTerm } from '@/components/catalyst/description-list';
import { Divider } from '@/components/catalyst/divider';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text, TextLink } from '@/components/catalyst/text';
import { GameRoles } from '@/components/games/GameRoles';
import AppLayout from '@/layouts/AppLayout';
import type { GameSummary, SharedProps, User } from '@/types';
import { races } from '@/welcome/races';

type Overview = {
    accounts: number;
    joined_this_week: number;
    games: number;
    active_players: number;
    pending_invitations: number;
    expiring_soon: number;
    recent_users: User[];
};

function greeting(now: Date): string {
    const hour = now.getHours();
    if (hour < 12) {
        return 'Good morning';
    }
    if (hour < 18) {
        return 'Good afternoon';
    }
    return 'Good evening';
}

function formatDate(value: string): string {
    return new Date(value).toLocaleDateString(undefined, { dateStyle: 'medium' });
}

function Stat({ title, value, href, detail }: { title: string; value: number; href: string; detail: string }) {
    return (
        <div className="text-zinc-950 dark:text-white">
            <Divider />
            <div className="mt-6 text-lg/6 font-medium sm:text-sm/6">{title}</div>
            <div className="mt-3 text-3xl/8 font-semibold sm:text-2xl/8">{value}</div>
            <Text className="mt-3">
                <TextLink href={href}>{detail}</TextLink>
            </Text>
        </div>
    );
}

function AdminOverview({ overview }: { overview: Overview }) {
    return (
        <>
            <Subheading className="mt-12">Overview</Subheading>
            <div className="mt-4 grid gap-8 sm:grid-cols-2 xl:grid-cols-4">
                <Stat
                    title="Accounts"
                    value={overview.accounts}
                    href="/admin/invitations"
                    detail={`${overview.joined_this_week} joined this week`}
                />
                <Stat title="Games" value={overview.games} href="/games" detail="See all games" />
                <Stat
                    title="Active players"
                    value={overview.active_players}
                    href="/games"
                    detail="Accounts with an active position"
                />
                <Stat
                    title="Pending invitations"
                    value={overview.pending_invitations}
                    href="/admin/invitations"
                    detail={`${overview.expiring_soon} expire within 48 hours`}
                />
            </div>

            <Subheading className="mt-14">Recent sign-ups</Subheading>
            <Table className="mt-4">
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Role</TableHeader>
                        <TableHeader className="text-right">Joined</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {overview.recent_users.map((user) => (
                        <TableRow key={user.id}>
                            <TableCell className="font-medium">{user.name}</TableCell>
                            <TableCell className="text-zinc-500 dark:text-zinc-400">{user.email}</TableCell>
                            <TableCell>
                                <Badge color={user.is_admin ? 'blue' : 'zinc'}>
                                    {user.is_admin ? 'Administrator' : 'Member'}
                                </Badge>
                            </TableCell>
                            <TableCell className="text-right text-zinc-500 dark:text-zinc-400">
                                {formatDate(user.created_at)}
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </>
    );
}

export default function Dashboard({ games, overview }: { games: GameSummary[]; overview?: Overview }) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;

    if (!user) {
        return null;
    }

    return (
        <AppLayout>
            <Heading>
                {greeting(new Date())}, {user.name}
            </Heading>

            {overview && <AdminOverview overview={overview} />}

            <div className="mt-14 grid gap-x-12 gap-y-14 lg:grid-cols-2">
                <section>
                    <Subheading>Your games</Subheading>
                    <Divider className="mt-4" />
                    {games.length === 0 ? (
                        <div className="mt-6 rounded-lg border border-dashed border-zinc-300 px-6 py-10 text-center">
                            <Text>You aren’t in a game yet.</Text>
                            <Text className="mt-1">Your positions will appear here once you join one.</Text>
                        </div>
                    ) : (
                        <ul className="divide-y divide-zinc-950/5 dark:divide-white/10">
                            {games.map((game) => (
                                <li key={game.id} className="flex items-center justify-between gap-4 py-4">
                                    <div className="min-w-0">
                                        <TextLink href={`/games/${game.id}`} className="font-medium">
                                            {game.name}
                                        </TextLink>
                                        <Text className="!text-xs/5">{game.active_players_count} active players</Text>
                                    </div>
                                    <GameRoles game={game} />
                                </li>
                            ))}
                        </ul>
                    )}
                </section>

                <section>
                    <Subheading>Your account</Subheading>
                    <DescriptionList className="mt-4">
                        <DescriptionTerm>Name</DescriptionTerm>
                        <DescriptionDetails>{user.name}</DescriptionDetails>
                        <DescriptionTerm>Email</DescriptionTerm>
                        <DescriptionDetails>{user.email}</DescriptionDetails>
                        <DescriptionTerm>Role</DescriptionTerm>
                        <DescriptionDetails>{user.is_admin ? 'Administrator' : 'Member'}</DescriptionDetails>
                        <DescriptionTerm>Member since</DescriptionTerm>
                        <DescriptionDetails>{formatDate(user.created_at)}</DescriptionDetails>
                    </DescriptionList>
                </section>
            </div>

            <section className="mt-14">
                <Subheading>The races of Medokh</Subheading>
                <Divider className="mt-4" />
                <ul className="mt-6 grid grid-cols-2 gap-6 sm:grid-cols-3 xl:grid-cols-6">
                    {races.map((race) => (
                        <li key={race.name}>
                            <img
                                src={race.image}
                                alt={`${race.name}, drawn as a 1960s comic book panel`}
                                loading="lazy"
                                className="aspect-[3/2] w-full rounded-sm object-cover ring-2 ring-zinc-950"
                            />
                            <div className="mt-2 font-serif text-lg text-blue-900 italic dark:text-blue-300">
                                {race.name}
                            </div>
                            <Text className="mt-0.5 !text-xs/5">{race.description}</Text>
                        </li>
                    ))}
                </ul>
            </section>
        </AppLayout>
    );
}
