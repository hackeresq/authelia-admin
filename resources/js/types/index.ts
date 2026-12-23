export interface Admin {
    username: string;
    display_name: string;
    email: string;
}

export interface SharedProps {
    name: string;
    auth: { user: Admin | null };
    pendingChanges?: boolean;
    [key: string]: unknown;
}

export interface User {
    username: string;
    display_name: string;
    email: string;
    groups: string[];
    disabled: boolean;
}

export interface Client {
    id: number;
    client_id: string;
    name: string;
    public: boolean;
    policy: 'one_factor' | 'two_factor';
    require_pkce: boolean;
    token_auth_method: '' | 'client_secret_basic' | 'client_secret_post';
    redirect_uris: string[];
    scopes: string[];
    created_at: string;
    updated_at: string;
}

export interface AuditEntry {
    id: number;
    actor: string;
    action: string;
    subject: string;
    created_at: string;
}

export interface Notice {
    title: string;
    detail: string;
    import: boolean;
}
