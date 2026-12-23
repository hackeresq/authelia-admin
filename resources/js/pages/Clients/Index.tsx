import { Link } from '@inertiajs/react';
import Notices from '../../components/Notices';
import { Badge, ButtonLink, Card, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Client, Notice } from '../../types';

export default function Index({ clients, notices }: { clients: Client[]; notices: Notice[] }) {
    return (
        <AppLayout title="Clients">
            <PageHeader
                title="Clients"
                description="Applications that sign users in through Authelia with OpenID Connect. Changes go live when you deploy them."
                action={<ButtonLink href="/clients/create">New client</ButtonLink>}
            />
            <Notices notices={notices} />

            <Card className="overflow-x-auto">
                {clients.length === 0 ? (
                    <div className="p-8 text-center">
                        <p className="text-sm text-slate-600">
                            No clients yet. Add one for each application that should offer "Sign in with Authelia".
                        </p>
                    </div>
                ) : (
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-slate-200 text-xs text-slate-500 uppercase">
                            <tr>
                                <th className="px-5 py-3 font-medium">Client</th>
                                <th className="px-5 py-3 font-medium">Type</th>
                                <th className="px-5 py-3 font-medium">Policy</th>
                                <th className="px-5 py-3 font-medium">Redirect URIs</th>
                                <th className="px-5 py-3" />
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {clients.map((client) => (
                                <tr key={client.id}>
                                    <td className="px-5 py-3">
                                        <Link
                                            href={`/clients/${client.id}/edit`}
                                            className="font-medium text-slate-900 hover:text-indigo-600"
                                        >
                                            {client.name}
                                        </Link>
                                        <div className="font-mono text-xs text-slate-500">{client.client_id}</div>
                                    </td>
                                    <td className="px-5 py-3">
                                        <Badge>{client.public ? 'Public' : 'Confidential'}</Badge>
                                    </td>
                                    <td className="px-5 py-3 text-slate-700">
                                        {client.policy === 'two_factor'
                                            ? 'Two factors'
                                            : client.policy === 'one_factor'
                                              ? 'One factor'
                                              : client.policy}
                                    </td>
                                    <td className="px-5 py-3 font-mono text-xs break-all text-slate-600">
                                        {client.redirect_uris.map((uri) => (
                                            <div key={uri}>{uri}</div>
                                        ))}
                                    </td>
                                    <td className="px-5 py-3 text-right">
                                        <Link
                                            href={`/clients/${client.id}/edit`}
                                            className="font-medium text-indigo-600 hover:text-indigo-500"
                                        >
                                            Edit
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </Card>
        </AppLayout>
    );
}
