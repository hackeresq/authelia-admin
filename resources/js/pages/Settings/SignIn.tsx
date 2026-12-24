import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import SettingsTabs from '../../components/SettingsTabs';
import { Button, Card, Checkbox, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    portal: string;
    enabled: boolean;
    required: boolean;
    redirectURI: string;
    throughAuthelia: boolean;
}

export default function SignIn({ portal, enabled, required, redirectURI, throughAuthelia }: Props) {
    const { data, setData, put, processing, errors } = useForm({ enabled, required });

    function save(event: FormEvent) {
        event.preventDefault();
        put('/settings/sign-in', { preserveScroll: true });
    }

    return (
        <AppLayout title="Sign-in">
            <PageHeader title="Settings" />
            <SettingsTabs />

            <form onSubmit={save} className="max-w-2xl space-y-6">
                <Card className="space-y-4 p-6">
                    <p className="text-sm text-slate-700">
                        By default you sign in here with your Authelia password alone, checked against the users file.
                        Signing in through Authelia adds its second factor.
                    </p>

                    {portal === '' ? (
                        <p className="text-sm text-slate-700">
                            Authelia's address couldn't be read from configuration.yml. Set{' '}
                            <code className="font-mono">AUTHELIA_PORTAL_URL</code> to where users reach Authelia to turn
                            this on.
                        </p>
                    ) : (
                        <>
                            <div>
                                <Checkbox
                                    label="Sign in through Authelia"
                                    hint={`Registers this application as a client at ${portal}, for members of the admin group, with two factors. Turning this on or off restarts Authelia.`}
                                    checked={data.enabled}
                                    onChange={(event) =>
                                        setData((current) => ({
                                            enabled: event.target.checked,
                                            required: event.target.checked && current.required,
                                        }))
                                    }
                                />
                                {errors.enabled && <p className="mt-1.5 text-sm text-red-600">{errors.enabled}</p>}
                            </div>

                            <div>
                                <Checkbox
                                    label="Turn the password form off"
                                    hint={
                                        throughAuthelia
                                            ? 'Passwords then only work here while Authelia is down, so you can still repair it.'
                                            : 'Sign in through Authelia once first. That proves it works before the password form goes away.'
                                    }
                                    checked={data.required}
                                    disabled={!data.enabled || (!throughAuthelia && !required)}
                                    disabledReason={
                                        data.enabled
                                            ? 'Sign in through Authelia once first. That proves it works before the password form goes away.'
                                            : 'Turn on signing in through Authelia first.'
                                    }
                                    onChange={(event) => setData('required', event.target.checked)}
                                />
                                {errors.required && <p className="mt-1.5 text-sm text-red-600">{errors.required}</p>}
                            </div>

                            <p className="text-sm text-slate-600">
                                Authelia sends you back to <code className="font-mono text-xs">{redirectURI}</code>,
                                which comes from <code className="font-mono text-xs">APP_URL</code>. It must be the
                                address you use for this application, over HTTPS.
                            </p>
                        </>
                    )}
                </Card>

                {portal !== '' && (
                    <Button type="submit" disabled={processing}>
                        {processing ? 'Working...' : 'Save'}
                    </Button>
                )}
            </form>
        </AppLayout>
    );
}
