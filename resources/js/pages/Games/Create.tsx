import { GameForm } from '@/components/games/GameForm';
import AppLayout from '@/layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="New game">
            <GameForm submitLabel="Create game" cancelHref="/games" />
        </AppLayout>
    );
}
