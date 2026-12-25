import { GameForm } from '@/components/games/GameForm';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

export default function Edit({ game }: { game: Game }) {
    return (
        <AppLayout title={`Edit ${game.name}`}>
            <GameForm game={game} submitLabel="Save changes" cancelHref={`/games/${game.id}`} />
        </AppLayout>
    );
}
