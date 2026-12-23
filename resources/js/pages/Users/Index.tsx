import { Link, router, usePage } from '@inertiajs/react';
import { Badge, ButtonLink, Card, PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { SharedProps, User } from '../../types';

interface Props {
    users: User[];
    adminGroup: string;
}

export default function Index({ users, adminGroup }: Props) {
    const self = usePage<SharedProps>().props.auth.user?.username;

    function destroy(user: User) {
        if (confirm(`Delete ${user.username}? They lose access to everything Authelia protects.`)) {
            router.delete(`/users/${encodeURIComponent(user.username)}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout title="Users">
            <PageHeader
                title="Users"
                description="The people in Authelia's users file. Changes take effect right away."
                action={<ButtonLink href="/users/create">New user</ButtonLink>}
            />

            <Card className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                    <thead className="border-b border-slate-200 text-xs text-slate-500 uppercase">
                        <tr>
                            <th className="px-5 py-3 font-medium">User</th>
                            <th className="px-5 py-3 font-medium">Email</th>
                            <th className="px-5 py-3 font-medium">Groups</th>
                            <th className="px-5 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100">
                        {users.map((user) => (
                            <tr key={user.username}>
                                <td className="px-5 py-3">
                                    <Link
                                        href={`/users/${encodeURIComponent(user.username)}/edit`}
                                        className="font-medium text-slate-900 hover:text-indigo-600"
                                    >
                                        {user.display_name || user.username}
                                    </Link>
                                    <div className="flex items-center gap-2 text-slate-500">
                                        <span className="font-mono text-xs">{user.username}</span>
                                        {user.disabled && <Badge tone="red">Disabled</Badge>}
                                    </div>
                                </td>
                                <td className="px-5 py-3 text-slate-700">{user.email}</td>
                                <td className="px-5 py-3">
                                    <div className="flex flex-wrap gap-1">
                                        {user.groups.map((group) => (
                                            <Badge key={group} tone={group === adminGroup ? 'indigo' : 'slate'}>
                                                {group}
                                            </Badge>
                                        ))}
                                    </div>
                                </td>
                                <td className="px-5 py-3 text-right whitespace-nowrap">
                                    <Link
                                        href={`/users/${encodeURIComponent(user.username)}/edit`}
                                        className="font-medium text-indigo-600 hover:text-indigo-500"
                                    >
                                        Edit
                                    </Link>
                                    {user.username !== self && (
                                        <button
                                            type="button"
                                            onClick={() => destroy(user)}
                                            className="ml-4 font-medium text-red-600 hover:text-red-500"
                                        >
                                            Delete
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </Card>
        </AppLayout>
    );
}
