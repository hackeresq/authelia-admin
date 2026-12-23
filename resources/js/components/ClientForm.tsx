import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import type { Client } from '../types';
import ListInput from './ListInput';
import { Button, ButtonLink, Card, Checkbox, Field, Select, TextInput } from './ui';

const scopeHints: Record<string, string> = {
    openid: 'Required. Identifies the user.',
    profile: 'Username and display name.',
    email: 'Email address.',
    groups: 'Group membership.',
    offline_access: 'Refresh tokens, to stay signed in.',
    address: 'Postal address.',
    phone: 'Phone number.',
};

export default function ClientForm({ client, scopes }: { client?: Client; scopes: string[] }) {
    const { data, setData, post, put, processing, errors } = useForm({
        client_id: client?.client_id ?? '',
        name: client?.name ?? '',
        public: client?.public ?? false,
        policy: client?.policy ?? 'two_factor',
        require_pkce: client?.require_pkce ?? false,
        token_auth_method: client?.token_auth_method ?? 'client_secret_basic',
        redirect_uris: client?.redirect_uris ?? [],
        scopes: client?.scopes ?? ['openid', 'profile', 'email', 'groups'],
    });

    const allErrors = errors as Record<string, string | undefined>;

    function submit(event: FormEvent) {
        event.preventDefault();

        if (client) {
            put(`/clients/${client.id}`, { preserveScroll: true });
        } else {
            post('/clients');
        }
    }

    function toggleScope(scope: string, checked: boolean) {
        setData(
            'scopes',
            scopes.filter((other) => (other === scope ? checked : data.scopes.includes(other))),
        );
    }

    return (
        <form onSubmit={submit} className="max-w-2xl space-y-6">
            <Card className="space-y-4 p-6">
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field
                        label="Client ID"
                        error={errors.client_id}
                        hint={client ? "A client ID can't be changed." : 'The application sends this to Authelia.'}
                    >
                        <TextInput
                            value={data.client_id}
                            onChange={(event) => setData('client_id', event.target.value.trim())}
                            disabled={client !== undefined}
                            placeholder="grafana"
                            className="font-mono"
                            autoComplete="off"
                            required
                        />
                    </Field>
                    <Field label="Name" error={errors.name} hint="Shown to users on the consent screen.">
                        <TextInput
                            value={data.name}
                            onChange={(event) => setData('name', event.target.value)}
                            placeholder="Grafana"
                            autoComplete="off"
                            required
                        />
                    </Field>
                </div>

                <div>
                    <span className="block text-sm font-medium text-slate-800">Redirect URIs</span>
                    <span className="mt-0.5 block text-sm text-slate-500">
                        Where Authelia may send users back after they sign in. Copy these from the application's
                        documentation.
                    </span>
                    <div className="mt-1.5">
                        <ListInput
                            values={data.redirect_uris}
                            onChange={(values) => setData('redirect_uris', values)}
                            placeholder="https://app.example.com/oauth/callback"
                            errors={data.redirect_uris.map((_, index) => allErrors[`redirect_uris.${index}`])}
                        />
                    </div>
                    {errors.redirect_uris && <p className="mt-1.5 text-sm text-red-600">{errors.redirect_uris}</p>}
                </div>
            </Card>

            <Card className="space-y-4 p-6">
                <Field
                    label="Authorization policy"
                    error={errors.policy}
                    hint="What Authelia asks of a user who signs in to this application."
                >
                    <Select
                        value={data.policy}
                        onChange={(event) => setData('policy', event.target.value as Client['policy'])}
                    >
                        <option value="two_factor">Two factors (password and a second factor)</option>
                        <option value="one_factor">One factor (password only)</option>
                    </Select>
                </Field>

                <fieldset>
                    <legend className="text-sm font-medium text-slate-800">Scopes</legend>
                    <div className="mt-2 space-y-2">
                        {scopes.map((scope) => (
                            <Checkbox
                                key={scope}
                                label={scope}
                                hint={scopeHints[scope]}
                                checked={data.scopes.includes(scope)}
                                disabled={scope === 'openid'}
                                onChange={(event) => toggleScope(scope, event.target.checked)}
                            />
                        ))}
                    </div>
                    {errors.scopes && <p className="mt-1.5 text-sm text-red-600">{errors.scopes}</p>}
                </fieldset>
            </Card>

            <Card className="space-y-4 p-6">
                <Checkbox
                    label="Public client"
                    hint="For single-page and native apps that can't keep a secret. A public client has no secret and always uses PKCE."
                    checked={data.public}
                    onChange={(event) => setData('public', event.target.checked)}
                />
                <Checkbox
                    label="Require PKCE"
                    hint="Turn this on when the application supports PKCE (S256)."
                    checked={data.require_pkce || data.public}
                    disabled={data.public}
                    onChange={(event) => setData('require_pkce', event.target.checked)}
                />
                {!data.public && (
                    <Field
                        label="Token endpoint authentication"
                        error={errors.token_auth_method}
                        hint="How the application sends its secret. Most use HTTP Basic."
                    >
                        <Select
                            value={data.token_auth_method}
                            onChange={(event) =>
                                setData('token_auth_method', event.target.value as Client['token_auth_method'])
                            }
                        >
                            <option value="client_secret_basic">HTTP Basic (client_secret_basic)</option>
                            <option value="client_secret_post">Form field (client_secret_post)</option>
                            <option value="">Any method Authelia accepts</option>
                        </Select>
                    </Field>
                )}
            </Card>

            <div className="flex gap-3">
                <Button type="submit" disabled={processing}>
                    {client ? 'Save changes' : 'Create client'}
                </Button>
                <ButtonLink href="/clients" variant="secondary">
                    {client ? 'Back to clients' : 'Cancel'}
                </ButtonLink>
            </div>
        </form>
    );
}
