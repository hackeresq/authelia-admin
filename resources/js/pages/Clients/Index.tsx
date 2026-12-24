import { Link } from '@inertiajs/react';
import { useState } from 'react';
import ClientLogo from '../../components/ClientLogo';
import Notices from '../../components/Notices';
import { Badge, ButtonLink, Card, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Client, Notice } from '../../types';

type View = 'cards' | 'table';

const viewKey = 'authelia-admin:clients-view';

function savedView(): View {
    try {
        return localStorage.getItem(viewKey) === 'table' ? 'table' : 'cards';
    } catch {
        return 'cards';
    }
}

function policyLabel(policy: string) {
    return policy === 'two_factor' ? 'Two factors' : policy === 'one_factor' ? 'One factor' : policy;
}

export default function Index({ clients, notices }: { clients: Client[]; notices: Notice[] }) {
    const [view, setView] = useState<View>(savedView);

    function choose(chosen: View) {
        setView(chosen);
        try {
            localStorage.setItem(viewKey, chosen);
        } catch {
            // The choice still holds for this visit.
        }
    }

    return (
        <AppLayout title="Clients">
            <PageHeader
                title="Clients"
                description="Applications that sign users in through Authelia with OpenID Connect. Changes go live when you deploy them."
                action={
                    <div className="flex items-center gap-3">
                        {clients.length > 0 && (
                            <div
                                role="group"
                                aria-label="View"
                                className="flex rounded-md shadow-xs ring-1 ring-slate-300 ring-inset"
                            >
                                {(['cards', 'table'] as const).map((option) => (
                                    <button
                                        key={option}
                                        type="button"
                                        aria-pressed={view === option}
                                        onClick={() => choose(option)}
                                        className={`px-3 py-2 text-sm font-medium first:rounded-l-md last:rounded-r-md ${
                                            view === option
                                                ? 'bg-slate-900 text-white'
                                                : 'bg-white text-slate-700 hover:bg-slate-50'
                                        }`}
                                    >
                                        {option === 'cards' ? 'Cards' : 'Table'}
                                    </button>
                                ))}
                            </div>
                        )}
                        <ButtonLink href="/clients/create">New client</ButtonLink>
                    </div>
                }
            />
            <Notices notices={notices} />

            {clients.length === 0 ? (
                <Card className="p-8 text-center">
                    <p className="text-sm text-slate-600">
                        No clients yet. Add one for each application that should offer "Sign in with Authelia".
                    </p>
                </Card>
            ) : view === 'cards' ? (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {clients.map((client) => (
                        <Link key={client.id} href={`/clients/${client.id}/edit`} className="group">
                            <Card className="flex h-full flex-col p-5 transition group-hover:shadow-md group-hover:ring-slate-300">
                                <div className="flex items-start gap-3">
                                    <ClientLogo client={client} />
                                    <div className="min-w-0 grow">
                                        <h2 className="truncate font-semibold text-slate-900 group-hover:text-indigo-600">
                                            {client.name}
                                        </h2>
                                        <p className="truncate font-mono text-xs text-slate-500">{client.client_id}</p>
                                    </div>
                                    <Badge>{client.public ? 'Public' : 'Confidential'}</Badge>
                                </div>

                                <dl className="mt-4 space-y-2 text-sm">
                                    <div className="flex gap-2">
                                        <dt className="w-16 shrink-0 text-slate-500">Policy</dt>
                                        <dd className="text-slate-800">{policyLabel(client.policy)}</dd>
                                    </div>
                                    {(client.allowed_groups ?? []).length > 0 && (
                                        <div className="flex gap-2">
                                            <dt className="w-16 shrink-0 text-slate-500">Groups</dt>
                                            <dd className="flex flex-wrap gap-1">
                                                {(client.allowed_groups ?? []).map((group) => (
                                                    <Badge key={group} tone="indigo">
                                                        {group}
                                                    </Badge>
                                                ))}
                                            </dd>
                                        </div>
                                    )}
                                    <div className="flex gap-2">
                                        <dt className="w-16 shrink-0 text-slate-500">Scopes</dt>
                                        <dd className="text-slate-800">{client.scopes.join(', ')}</dd>
                                    </div>
                                </dl>

                                <div className="mt-4 border-t border-slate-100 pt-3 font-mono text-xs break-all text-slate-600">
                                    {client.redirect_uris.map((uri) => (
                                        <div key={uri}>{uri}</div>
                                    ))}
                                </div>
                            </Card>
                        </Link>
                    ))}
                </div>
            ) : (
                <Card className="overflow-x-auto">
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
                                        <div className="flex items-center gap-3">
                                            <ClientLogo client={client} size="small" />
                                            <div>
                                                <Link
                                                    href={`/clients/${client.id}/edit`}
                                                    className="font-medium text-slate-900 hover:text-indigo-600"
                                                >
                                                    {client.name}
                                                </Link>
                                                <div className="font-mono text-xs text-slate-500">
                                                    {client.client_id}
                                                </div>
                                            </div>
                                        </div>
                                    </td>
                                    <td className="px-5 py-3">
                                        <Badge>{client.public ? 'Public' : 'Confidential'}</Badge>
                                    </td>
                                    <td className="px-5 py-3 text-slate-700">{policyLabel(client.policy)}</td>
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
                </Card>
            )}
        </AppLayout>
    );
}
