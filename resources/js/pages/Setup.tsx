import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Button, Card, Field, Select, TextInput } from '../components/ui';
import GuestLayout from '../layouts/GuestLayout';

interface Props {
    configExists: boolean;
    adminGroup: string;
}

export default function Setup({ configExists, adminGroup }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        token: '',
        domain: '',
        url: '',
        policy: 'two_factor',
        username: '',
        display_name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        post('/setup');
    }

    function setDomain(domain: string) {
        const suggested = (value: string) => (value === '' ? '' : `https://auth.${value}`);

        setData((current) => ({
            ...current,
            domain,
            url: current.url === suggested(current.domain) ? suggested(domain) : current.url,
        }));
    }

    return (
        <GuestLayout title="Getting started" wide>
            <form onSubmit={submit} className="space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight text-slate-900">Getting started</h1>
                    <p className="mt-1 text-sm text-slate-600">
                        {configExists
                            ? 'Authelia already has a configuration. Create the first administrator to finish.'
                            : 'Authelia has no configuration yet. This writes one, creates the first administrator, and starts Authelia.'}
                    </p>
                </div>

                <Card className="space-y-4 p-6">
                    <h2 className="font-semibold text-slate-900">1. Prove it's you</h2>
                    <Field
                        label="Setup token"
                        error={errors.token}
                        hint={
                            <>
                                Printed in this container's logs when this page loads. Look for "Authelia Admin setup
                                token", for example with <code className="font-mono">docker logs authelia-admin</code>.
                            </>
                        }
                    >
                        <TextInput
                            value={data.token}
                            onChange={(event) => setData('token', event.target.value.trim())}
                            autoComplete="off"
                            className="font-mono"
                            required
                        />
                    </Field>
                </Card>

                {!configExists && (
                    <Card className="space-y-4 p-6">
                        <h2 className="font-semibold text-slate-900">2. Your domain</h2>
                        <Field
                            label="Root domain"
                            error={errors.domain}
                            hint="Authelia's session cookie covers this domain and every subdomain."
                        >
                            <TextInput
                                value={data.domain}
                                onChange={(event) => setDomain(event.target.value.trim())}
                                placeholder="example.com"
                                required
                            />
                        </Field>
                        <Field
                            label="Authelia URL"
                            error={errors.url}
                            hint="Where your reverse proxy serves Authelia's login portal. It must use HTTPS."
                        >
                            <TextInput
                                value={data.url}
                                onChange={(event) => setData('url', event.target.value.trim())}
                                placeholder="https://auth.example.com"
                                required
                            />
                        </Field>
                        <Field
                            label="Default policy"
                            error={errors.policy}
                            hint="What Authelia asks of users on every subdomain. You can refine the rules in configuration.yml later."
                        >
                            <Select value={data.policy} onChange={(event) => setData('policy', event.target.value)}>
                                <option value="two_factor">Two factors (password and a second factor)</option>
                                <option value="one_factor">One factor (password only)</option>
                            </Select>
                        </Field>
                    </Card>
                )}

                <Card className="space-y-4 p-6">
                    <h2 className="font-semibold text-slate-900">{configExists ? '2' : '3'}. First administrator</h2>
                    <p className="text-sm text-slate-600">
                        A regular Authelia user in the <code className="font-mono">{adminGroup}</code> group. Members of
                        that group may sign in here.
                    </p>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Username" error={errors.username}>
                            <TextInput
                                value={data.username}
                                onChange={(event) => setData('username', event.target.value)}
                                autoComplete="username"
                                required
                            />
                        </Field>
                        <Field label="Display name" error={errors.display_name}>
                            <TextInput
                                value={data.display_name}
                                onChange={(event) => setData('display_name', event.target.value)}
                                autoComplete="name"
                                required
                            />
                        </Field>
                    </div>
                    <Field label="Email" error={errors.email}>
                        <TextInput
                            type="email"
                            value={data.email}
                            onChange={(event) => setData('email', event.target.value)}
                            autoComplete="email"
                            required
                        />
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Password" error={errors.password} hint="At least 8 characters.">
                            <TextInput
                                type="password"
                                value={data.password}
                                onChange={(event) => setData('password', event.target.value)}
                                autoComplete="new-password"
                                required
                            />
                        </Field>
                        <Field label="Confirm password" hint="Type it once more.">
                            <TextInput
                                type="password"
                                value={data.password_confirmation}
                                onChange={(event) => setData('password_confirmation', event.target.value)}
                                autoComplete="new-password"
                                required
                            />
                        </Field>
                    </div>
                </Card>

                <Button type="submit" disabled={processing}>
                    {processing ? 'Setting up...' : 'Finish setup'}
                </Button>
            </form>
        </GuestLayout>
    );
}
