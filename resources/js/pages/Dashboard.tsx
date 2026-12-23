import { Link } from '@inertiajs/react';
import Notices from '../components/Notices';
import { Badge, Card, PageHeader } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import type { AuditEntry, Notice } from '../types';

interface Props {
    userCount: number;
    clientCount: number;
    healthy: boolean;
    activity: AuditEntry[];
    notices: Notice[];
}

export default function Dashboard({ userCount, clientCount, healthy, activity, notices }: Props) {
    return (
        <AppLayout title="Dashboard">
            <PageHeader title="Dashboard" />
            <Notices notices={notices} />

            <div className="grid gap-4 sm:grid-cols-3">
                <Card className="p-5">
                    <p className="text-sm text-slate-600">Authelia</p>
                    <p className="mt-2">
                        {healthy ? <Badge tone="green">Healthy</Badge> : <Badge tone="red">Not responding</Badge>}
                    </p>
                </Card>
                <Link href="/users">
                    <Card className="p-5 transition hover:ring-slate-300">
                        <p className="text-sm text-slate-600">Users</p>
                        <p className="mt-1 text-2xl font-semibold text-slate-900">{userCount}</p>
                    </Card>
                </Link>
                <Link href="/clients">
                    <Card className="p-5 transition hover:ring-slate-300">
                        <p className="text-sm text-slate-600">OpenID Connect clients</p>
                        <p className="mt-1 text-2xl font-semibold text-slate-900">{clientCount}</p>
                    </Card>
                </Link>
            </div>

            <h2 className="mt-10 mb-3 text-sm font-semibold text-slate-900">Recent activity</h2>
            <Card>
                {activity.length === 0 ? (
                    <p className="p-5 text-sm text-slate-600">Changes made here will be listed once there are some.</p>
                ) : (
                    <ul className="divide-y divide-slate-100">
                        {activity.map((entry) => (
                            <li
                                key={entry.id}
                                className="flex flex-wrap items-baseline justify-between gap-2 px-5 py-3 text-sm"
                            >
                                <span className="text-slate-800">
                                    <span className="font-medium">{entry.actor}</span> {lowerFirst(entry.action)}{' '}
                                    <span className="font-mono">{entry.subject}</span>
                                </span>
                                <time dateTime={entry.created_at} className="text-slate-500">
                                    {new Date(entry.created_at).toLocaleString()}
                                </time>
                            </li>
                        ))}
                    </ul>
                )}
            </Card>
        </AppLayout>
    );
}

function lowerFirst(text: string) {
    return text.charAt(0).toLowerCase() + text.slice(1);
}
