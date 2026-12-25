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
        can: {
            manageInvitations: boolean;
        };
    };
};
