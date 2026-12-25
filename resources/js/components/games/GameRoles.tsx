import { Badge } from '@/components/catalyst/badge';
import type { GameSummary } from '@/types';

export function GameRoles({ game }: { game: GameSummary }) {
    if (!game.is_master && !game.player_status) {
        return <span className="text-zinc-400">—</span>;
    }

    return (
        <div className="flex flex-wrap gap-1.5">
            {game.is_master && <Badge color="blue">Game master</Badge>}
            {game.player_status === 'active' && <Badge color="lime">Player</Badge>}
            {game.player_status === 'inactive' && <Badge color="zinc">Player (inactive)</Badge>}
        </div>
    );
}
