import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import ClientForm from '../../components/ClientForm';
import LogoCard from '../../components/LogoCard';
import { Button, Card, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Client, ClientOptions } from '../../types';

export default function Edit({ client, ...options }: ClientOptions & { client: Client }) {
    const { clientSecret } = usePage().flash;
    const [copied, setCopied] = useState(false);

    function copy(secret: string) {
        void navigator.clipboard.writeText(secret).then(() => setCopied(true));
    }

    function regenerate() {
        if (confirm('Generate a new secret? The application stops working with the old one once you deploy.')) {
            router.post(`/clients/${client.id}/secret`, {}, { preserveScroll: true });
        }
    }

    function destroy() {
        if (confirm(`Delete ${client.client_id}? Its users can't sign in through Authelia once you deploy.`)) {
            router.delete(`/clients/${client.id}`);
        }
    }

    return (
        <AppLayout title={client.name}>
            <PageHeader title={client.name} />

            {typeof clientSecret === 'string' && (
                <div className="mb-6 max-w-2xl rounded-lg bg-indigo-50 p-5 ring-1 ring-indigo-200 ring-inset">
                    <h2 className="font-semibold text-indigo-950">Copy the client secret now</h2>
                    <p className="mt-1 text-sm text-indigo-900">
                        Only its hash is stored, so this is the one time you can see it. Paste it into the application's
                        settings.
                    </p>
                    <div className="mt-3 flex items-center gap-2">
                        <code className="grow rounded-md bg-white px-3 py-2 font-mono text-sm break-all text-slate-900 ring-1 ring-indigo-200">
                            {clientSecret}
                        </code>
                        <Button type="button" variant="secondary" onClick={() => copy(clientSecret)}>
                            {copied ? 'Copied' : 'Copy'}
                        </Button>
                    </div>
                </div>
            )}

            <LogoCard client={client} iconLookup={options.iconLookup} />

            <ClientForm key={client.updated_at} client={client} options={options} />

            <Card className="mt-10 max-w-2xl divide-y divide-slate-100">
                {!client.public && (
                    <div className="flex flex-wrap items-center justify-between gap-4 p-5">
                        <div>
                            <h2 className="text-sm font-medium text-slate-900">Client secret</h2>
                            <p className="text-sm text-slate-600">Lost the secret? Generate a new one.</p>
                        </div>
                        <Button type="button" variant="secondary" onClick={regenerate}>
                            Regenerate secret
                        </Button>
                    </div>
                )}
                <div className="flex flex-wrap items-center justify-between gap-4 p-5">
                    <div>
                        <h2 className="text-sm font-medium text-slate-900">Delete this client</h2>
                        <p className="text-sm text-slate-600">It stays live in Authelia until you deploy.</p>
                    </div>
                    <Button type="button" variant="danger" onClick={destroy}>
                        Delete client
                    </Button>
                </div>
            </Card>
        </AppLayout>
    );
}
