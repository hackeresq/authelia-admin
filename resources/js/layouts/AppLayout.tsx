import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { Button } from '../components/ui';
import type { SharedProps } from '../types';

const navigation = [
    { label: 'Dashboard', href: '/', match: (url: string) => url === '/' },
    { label: 'Users', href: '/users', match: (url: string) => url.startsWith('/users') },
    { label: 'Clients', href: '/clients', match: (url: string) => url.startsWith('/clients') },
    { label: 'Access', href: '/access-control', match: (url: string) => url.startsWith('/access-control') },
    { label: 'Activity', href: '/activity', match: (url: string) => url.startsWith('/activity') },
    { label: 'Notifications', href: '/notifications', match: (url: string) => url.startsWith('/notifications') },
    { label: 'Settings', href: '/settings/email', match: (url: string) => url.startsWith('/settings') },
];

const flashTones = {
    success: 'bg-green-50 text-green-800 ring-green-200',
    warning: 'bg-amber-50 text-amber-900 ring-amber-200',
    error: 'bg-red-50 text-red-800 ring-red-200',
};

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const page = usePage<SharedProps>();
    const { auth, pendingChanges, appVersion } = page.props;
    const path = page.url.split('?')[0];
    const [deploying, setDeploying] = useState(false);

    function deploy() {
        router.post(
            '/deployments',
            {},
            {
                preserveScroll: true,
                onStart: () => setDeploying(true),
                onFinish: () => setDeploying(false),
            },
        );
    }

    return (
        <>
            <Head title={title} />

            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-x-8 gap-y-2 px-4 py-3">
                    <div className="flex items-center gap-8">
                        <Link href="/" className="flex items-center gap-2.5 font-semibold text-slate-900">
                            <span className="grid size-7 place-items-center rounded-md bg-indigo-600 text-xs font-bold text-white">
                                A
                            </span>
                            Authelia Admin
                        </Link>
                        <nav className="flex gap-1">
                            {navigation.map((item) => (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className={`rounded-md px-3 py-1.5 text-sm font-medium ${
                                        item.match(path)
                                            ? 'bg-slate-100 text-slate-900'
                                            : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
                                    }`}
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </div>
                    <div className="flex items-center gap-4 text-sm">
                        <span className="text-slate-600">{auth.user?.display_name || auth.user?.username}</span>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="font-medium text-slate-700 hover:text-slate-900"
                        >
                            Sign out
                        </Link>
                    </div>
                </div>
            </header>

            {pendingChanges && (
                <div className="border-b border-amber-200 bg-amber-50">
                    <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-3 px-4 py-2.5">
                        <p className="text-sm text-amber-900">
                            <span className="font-medium">Client changes aren't live yet.</span> Deploying restarts
                            Authelia, which interrupts logins for a few seconds and can sign its users out.
                        </p>
                        <Button onClick={deploy} disabled={deploying}>
                            {deploying ? 'Restarting Authelia...' : 'Deploy changes'}
                        </Button>
                    </div>
                </div>
            )}

            <main className="mx-auto max-w-5xl px-4 py-8">
                <div className="mb-6 space-y-2 empty:hidden">
                    {(Object.keys(flashTones) as (keyof typeof flashTones)[]).map((kind) => {
                        const message = page.flash[kind];

                        return (
                            typeof message === 'string' && (
                                <div
                                    key={kind}
                                    role="status"
                                    className={`rounded-md px-4 py-3 text-sm ring-1 ring-inset ${flashTones[kind]}`}
                                >
                                    {message}
                                </div>
                            )
                        );
                    })}
                </div>
                {children}
            </main>

            <footer className="mx-auto max-w-5xl px-4 pb-8 text-xs text-slate-400">
                authelia-admin {/^\d/.test(appVersion) ? `v${appVersion}` : appVersion.slice(0, 12)}
            </footer>
        </>
    );
}
