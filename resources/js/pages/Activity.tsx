import { router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Badge, Button, Card, Field, PageHeader, Select, TextInput } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import type { Ban, SignIn } from '../types';

interface Props {
    available: boolean;
    canBan: boolean;
    signIns?: SignIn[];
    bans?: Ban[];
}

export default function Activity({ available, canBan, signIns = [], bans = [] }: Props) {
    const { data, setData, post, processing, errors, reset } = useForm({
        kind: 'user',
        subject: '',
        duration: '1 day',
        reason: '',
    });

    function ban(event: FormEvent) {
        event.preventDefault();
        post('/bans', { preserveScroll: true, onSuccess: () => reset() });
    }

    function lift(target: Ban) {
        if (confirm(`Lift the ban on ${target.subject}?`)) {
            router.delete(`/bans/${target.kind}/${target.id}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout title="Activity">
            <PageHeader title="Activity" description="Who signed in to Authelia, and who is banned from it." />

            {!available && (
                <Card className="mb-6 p-6 text-sm text-slate-700">
                    Sign-ins and bans are read from Authelia's SQLite database, which isn't in the directory shared with
                    this application. An Authelia that uses PostgreSQL or MySQL isn't supported here yet.
                </Card>
            )}

            {available && (
                <>
                    <h2 className="mb-3 text-sm font-semibold text-slate-900">Bans</h2>
                    <Card className="mb-4 overflow-x-auto">
                        {bans.length === 0 ? (
                            <p className="p-5 text-sm text-slate-600">Nobody is banned.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <tbody className="divide-y divide-slate-100">
                                    {bans.map((item) => (
                                        <tr key={`${item.kind}-${item.id}`}>
                                            <td className="px-5 py-3">
                                                <span className="font-mono text-slate-900">{item.subject}</span>{' '}
                                                <Badge>{item.kind === 'ip' ? 'IP address' : 'User'}</Badge>
                                                {item.reason && <div className="text-slate-600">{item.reason}</div>}
                                            </td>
                                            <td className="px-5 py-3 text-slate-600">
                                                {item.expires
                                                    ? `Until ${new Date(item.expires).toLocaleString()}`
                                                    : 'Permanent'}
                                            </td>
                                            <td className="px-5 py-3 text-slate-600">
                                                {item.source === 'regulation'
                                                    ? 'Too many failed sign-ins'
                                                    : 'Banned by hand'}
                                            </td>
                                            <td className="px-5 py-3 text-right">
                                                {canBan && (
                                                    <button
                                                        type="button"
                                                        onClick={() => lift(item)}
                                                        className="font-medium text-indigo-600 hover:text-indigo-500"
                                                    >
                                                        Lift ban
                                                    </button>
                                                )}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </Card>
                </>
            )}

            {canBan ? (
                <Card className="mb-10 p-5">
                    <form onSubmit={ban} className="grid items-start gap-4 sm:grid-cols-[9rem_1fr_9rem_1fr_auto]">
                        <Field label="Ban a" error={errors.kind}>
                            <Select value={data.kind} onChange={(event) => setData('kind', event.target.value)}>
                                <option value="user">User</option>
                                <option value="ip">IP address</option>
                            </Select>
                        </Field>
                        <Field label={data.kind === 'ip' ? 'IP address' : 'Username'} error={errors.subject}>
                            <TextInput
                                value={data.subject}
                                onChange={(event) => setData('subject', event.target.value.trim())}
                                required
                            />
                        </Field>
                        <Field label="For" error={errors.duration}>
                            <Select value={data.duration} onChange={(event) => setData('duration', event.target.value)}>
                                <option value="1 hour">1 hour</option>
                                <option value="1 day">1 day</option>
                                <option value="1 week">1 week</option>
                                <option value="permanent">Until lifted</option>
                            </Select>
                        </Field>
                        <Field label="Reason (optional)" error={errors.reason}>
                            <TextInput
                                value={data.reason}
                                onChange={(event) => setData('reason', event.target.value)}
                            />
                        </Field>
                        <Button type="submit" disabled={processing} className="sm:mt-6.5">
                            Ban
                        </Button>
                    </form>
                </Card>
            ) : (
                <p className="mb-10 text-sm text-slate-600">
                    Banning and lifting bans needs access to Authelia's container. Without it, use{' '}
                    <code className="font-mono text-xs">authelia storage bans</code> in that container.
                </p>
            )}

            {available && (
                <>
                    <h2 className="mb-3 text-sm font-semibold text-slate-900">Recent sign-ins</h2>
                    <Card className="overflow-x-auto">
                        {signIns.length === 0 ? (
                            <p className="p-5 text-sm text-slate-600">Nobody has signed in yet.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <thead className="border-b border-slate-200 text-xs text-slate-500 uppercase">
                                    <tr>
                                        <th className="px-5 py-3 font-medium">When</th>
                                        <th className="px-5 py-3 font-medium">User</th>
                                        <th className="px-5 py-3 font-medium">Result</th>
                                        <th className="px-5 py-3 font-medium">Step</th>
                                        <th className="px-5 py-3 font-medium">From</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-100">
                                    {signIns.map((signIn) => (
                                        <tr key={signIn.id}>
                                            <td className="px-5 py-2.5 whitespace-nowrap text-slate-600">
                                                {new Date(signIn.time).toLocaleString()}
                                            </td>
                                            <td className="px-5 py-2.5 font-mono text-slate-900">
                                                {signIn.username || (
                                                    <span className="font-sans text-slate-500">Unknown user</span>
                                                )}
                                            </td>
                                            <td className="px-5 py-2.5">
                                                {signIn.banned ? (
                                                    <Badge tone="red">Banned</Badge>
                                                ) : signIn.successful ? (
                                                    <Badge tone="green">Succeeded</Badge>
                                                ) : (
                                                    <Badge tone="red">Failed</Badge>
                                                )}
                                            </td>
                                            <td className="px-5 py-2.5 text-slate-600">
                                                {signIn.type === '1FA' ? 'Password' : signIn.type}
                                            </td>
                                            <td className="px-5 py-2.5 font-mono text-slate-600">{signIn.remote_ip}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </Card>
                </>
            )}
        </AppLayout>
    );
}
