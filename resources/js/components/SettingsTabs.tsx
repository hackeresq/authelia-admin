import { Link, usePage } from '@inertiajs/react';

const tabs = [
    { label: 'Email', href: '/settings/email' },
    { label: 'Sign-in', href: '/settings/sign-in' },
];

export default function SettingsTabs() {
    const path = usePage().url.split('?')[0];

    return (
        <nav className="mb-6 flex gap-1 border-b border-slate-200">
            {tabs.map((tab) => (
                <Link
                    key={tab.href}
                    href={tab.href}
                    className={`-mb-px border-b-2 px-3 py-2 text-sm font-medium ${
                        path === tab.href
                            ? 'border-indigo-600 text-indigo-700'
                            : 'border-transparent text-slate-600 hover:text-slate-900'
                    }`}
                >
                    {tab.label}
                </Link>
            ))}
        </nav>
    );
}
