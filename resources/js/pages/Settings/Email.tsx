import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import SettingsTabs from '../../components/SettingsTabs';
import { Button, Card, Field, PageHeader, Select, TextInput } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

interface Mailer {
    host: string;
    port: number;
    security: string;
    username: string;
    sender: string;
    sender_name: string;
}

interface Props {
    editable: boolean;
    mailer: Mailer | null;
    hasPassword: boolean;
}

const defaultPorts: Record<string, number> = { starttls: 587, tls: 465, none: 25 };

export default function Email({ editable, mailer, hasPassword }: Props) {
    const { data, setData, put, post, processing, errors, transform } = useForm({
        method: mailer ? 'smtp' : 'file',
        host: mailer?.host ?? '',
        port: mailer?.port ?? 587,
        security: mailer?.security ?? 'starttls',
        username: mailer?.username ?? '',
        password: '',
        sender: mailer?.sender ?? '',
        sender_name: mailer?.sender_name ?? 'Authelia',
    });

    // An empty password means "keep the saved one", which the server reads from a missing field.
    transform((form) => ({ ...form, password: form.password === '' ? null : form.password }));

    function save(event: FormEvent) {
        event.preventDefault();
        put('/settings/email', { preserveScroll: true });
    }

    function sendTest() {
        post('/settings/email/test', { preserveScroll: true });
    }

    function setSecurity(security: string) {
        setData((current) => ({
            ...current,
            security,
            port: current.port === defaultPorts[current.security] ? defaultPorts[security] : current.port,
        }));
    }

    return (
        <AppLayout title="Email">
            <PageHeader title="Settings" />
            <SettingsTabs />
            <p className="mb-6 max-w-2xl text-sm text-slate-600">
                Authelia emails users when they register a second factor or reset their password.
            </p>

            {!editable ? (
                <Card className="max-w-2xl p-6 text-sm text-slate-700">
                    configuration.yml isn't plain YAML, so its email settings can't be changed here. Edit the{' '}
                    <code className="font-mono">notifier</code> section by hand.
                </Card>
            ) : (
                <form onSubmit={save} className="max-w-2xl space-y-6">
                    <Card className="space-y-4 p-6">
                        <Field label="Delivery" error={errors.method}>
                            <Select value={data.method} onChange={(event) => setData('method', event.target.value)}>
                                <option value="file">Write emails to a file (read them under Notifications)</option>
                                <option value="smtp">Send through a mail server</option>
                            </Select>
                        </Field>

                        {data.method === 'smtp' && (
                            <>
                                <div className="grid gap-4 sm:grid-cols-[1fr_7rem]">
                                    <Field label="Mail server" error={errors.host}>
                                        <TextInput
                                            value={data.host}
                                            onChange={(event) => setData('host', event.target.value.trim())}
                                            placeholder="smtp.example.com"
                                            required
                                        />
                                    </Field>
                                    <Field label="Port" error={errors.port}>
                                        <TextInput
                                            type="number"
                                            value={data.port}
                                            onChange={(event) => setData('port', Number(event.target.value))}
                                            required
                                        />
                                    </Field>
                                </div>
                                <Field label="Encryption" error={errors.security}>
                                    <Select value={data.security} onChange={(event) => setSecurity(event.target.value)}>
                                        <option value="starttls">STARTTLS (usually port 587)</option>
                                        <option value="tls">TLS (usually port 465)</option>
                                        <option value="none">None, for a mail server on your own network</option>
                                    </Select>
                                </Field>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field
                                        label="Username"
                                        error={errors.username}
                                        hint="Leave empty if the server needs none."
                                    >
                                        <TextInput
                                            value={data.username}
                                            onChange={(event) => setData('username', event.target.value)}
                                            autoComplete="off"
                                        />
                                    </Field>
                                    <Field
                                        label="Password"
                                        error={errors.password}
                                        hint={
                                            hasPassword
                                                ? 'Leave empty to keep the saved one.'
                                                : 'Stored in configuration.yml.'
                                        }
                                    >
                                        <TextInput
                                            type="password"
                                            value={data.password}
                                            onChange={(event) => setData('password', event.target.value)}
                                            autoComplete="new-password"
                                        />
                                    </Field>
                                </div>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="From address" error={errors.sender}>
                                        <TextInput
                                            type="email"
                                            value={data.sender}
                                            onChange={(event) => setData('sender', event.target.value.trim())}
                                            placeholder="authelia@example.com"
                                            required
                                        />
                                    </Field>
                                    <Field label="From name" error={errors.sender_name}>
                                        <TextInput
                                            value={data.sender_name}
                                            onChange={(event) => setData('sender_name', event.target.value)}
                                        />
                                    </Field>
                                </div>
                            </>
                        )}
                    </Card>

                    <div className="flex flex-wrap items-center gap-3">
                        <Button type="submit" disabled={processing}>
                            {processing ? 'Working...' : 'Save and restart Authelia'}
                        </Button>
                        {data.method === 'smtp' && (
                            <Button type="button" variant="secondary" disabled={processing} onClick={sendTest}>
                                Send a test email to yourself
                            </Button>
                        )}
                    </div>
                    <p className="text-sm text-slate-600">
                        Authelia checks the mail server when it starts. If it can't connect, the previous settings come
                        back.
                    </p>
                </form>
            )}
        </AppLayout>
    );
}
