export interface Admin {
    username: string;
    display_name: string;
    email: string;
}

export interface SharedProps {
    name: string;
    appVersion: string;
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
    policy: string;
    require_pkce: boolean;
    token_auth_method: '' | 'client_secret_basic' | 'client_secret_post';
    redirect_uris: string[];
    scopes: string[];
    consent_mode: string;
    consent_duration: string;
    allowed_groups: string[] | null;
    lifespan: string;
    token_lifespans: { access_token: string; refresh_token: string; id_token: string };
    logo_type: string;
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

export interface ClientOptions {
    scopes: string[];
    policies: string[];
    lifespans: string[];
    groups: string[];
    iconLookup: boolean;
}

export interface SecondFactors {
    totp: { created_at: string; last_used_at: string | null } | null;
    passkeys: { description: string; created_at: string; last_used_at: string | null }[];
}

export interface SignIn {
    id: number;
    time: string;
    successful: boolean;
    banned: boolean;
    username: string;
    type: string;
    remote_ip: string;
}

export interface Ban {
    id: number;
    kind: 'user' | 'ip';
    subject: string;
    time: string;
    expires: string | null;
    source: string;
    reason: string;
}
