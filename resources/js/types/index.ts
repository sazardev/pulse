export interface User {
    id: number;
    name: string;
    email: string;
    username?: string | null;
    avatar_path?: string | null;
    email_verified_at: string | null;
    onboarded_at?: string | null;
    notify_email_mentions?: boolean;
    notify_email_assignments?: boolean;
    notify_email_comments?: boolean;
}

export interface Team {
    id: number;
    owner_id: number;
    name: string;
    slug: string;
}

export interface TeamMember {
    id: number;
    team_id: number;
    user_id: number;
    role: string;
    user?: User;
    team?: Team;
}

export interface Invitation {
    id: number;
    team_id: number;
    email: string;
    role: string;
    expires_at: string;
    created_at: string;
}

export interface Comment {
    id: number;
    incident_id: number;
    user_id: number;
    body: string;
    created_at: string;
    user?: User;
}

export interface Activity {
    id: number;
    incident_id: number;
    team_id: number | null;
    user_id: number;
    action: string;
    description: string;
    created_at: string;
    user?: User;
}

export interface UserNotification {
    id: number;
    type: string;
    message: string;
    url: string | null;
    read_at: string | null;
    created_at: string;
}

export interface APIToken {
    id: number;
    name: string;
    last_used_at: string | null;
    created_at: string;
}

export interface IncidentTag {
    id: number;
    incident_id: number;
    tag: string;
}

export interface Incident {
    id: number;
    team_id: number;
    user_id: number;
    assignee_id: number | null;
    title: string;
    description: string;
    category: string;
    severity: string;
    status: string;
    acknowledged_at: string | null;
    resolved_at: string | null;
    closed_at: string | null;
    sla_due_at: string | null;
    created_at: string;
    updated_at: string;
    postmortem?: string | null;
    duplicate_of_id?: number | null;
    duplicate_of?: Incident;
    user?: User;
    assignee?: User;
    tags?: IncidentTag[];
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    prev_page_url: string | null;
    next_page_url: string | null;
}

export interface Attachment {
    id: number;
    incident_id: number;
    user_id: number;
    name: string;
    mime: string;
    size: number;
    created_at: string;
    user?: User;
}

export interface DailyCount {
    day: string;
    count: number;
}

export interface SharedProps {
    name: string;
    status: string | null;
    token?: string | null;
    auth: { user: User | null };
    errors: Record<string, string>;
    currentTeam?: Team;
    myTeams?: TeamMember[];
    socialProviders?: string[];
    unreadNotifications?: number;
    [key: string]: unknown;
}

export interface ConversationMember {
    id: number;
    conversation_id: number;
    user_id: number;
    last_read_at: string | null;
    user?: User;
}

export interface MessageReaction {
    id: number;
    message_id: number;
    user_id: number;
    emoji: string;
}

export interface Message {
    id: number;
    conversation_id: number;
    user_id: number;
    parent_id: number | null;
    kind: string;
    body: string;
    created_at: string;
    user?: User;
    parent?: Message;
    reactions?: MessageReaction[];
}

export interface Conversation {
    id: number;
    team_id: number;
    created_by: number;
    name: string | null;
    type: string;
    created_at: string;
    members?: ConversationMember[];
}
