export type User = {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
};

export type InvitationStatus = 'pending' | 'accepted' | 'expired';

export type Invitation = {
    id: number;
    email: string;
    invited_by: number;
    expires_at: string;
    accepted_at: string | null;
    created_at: string;
    updated_at: string;
    status: InvitationStatus;
    inviter?: User | null;
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: {
        user: User | null;
        impersonating: boolean;
        can: {
            manageInvitations: boolean;
        };
    };
};

export type PlayerStatus = 'active' | 'inactive';

export type Game = {
    id: number;
    name: string;
    description: string | null;
    created_by: number;
    started_at: string | null;
    created_at: string;
    updated_at: string;
};

export type GameSummary = Game & {
    active_players_count: number;
    is_master: boolean;
    player_status: PlayerStatus | null;
};

export type GamePlayer = {
    id: number;
    user_id: number;
    tribe_id?: number;
    name: string;
    email?: string;
    status: PlayerStatus;
    joined_at: string;
};

export type GameMaster = {
    id: number;
    user_id: number;
    name: string;
    email?: string;
};
