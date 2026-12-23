import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function GuestLayout({
    title,
    wide = false,
    children,
}: {
    title: string;
    wide?: boolean;
    children: ReactNode;
}) {
    return (
        <>
            <Head title={title} />
            <div className="flex min-h-screen flex-col items-center px-4 py-12 sm:py-20">
                <div className="mb-8 flex items-center gap-2.5 text-lg font-semibold text-slate-900">
                    <span className="grid size-8 place-items-center rounded-md bg-indigo-600 text-sm font-bold text-white">
                        A
                    </span>
                    Authelia Admin
                </div>
                <main className={`w-full ${wide ? 'max-w-2xl' : 'max-w-sm'}`}>{children}</main>
            </div>
        </>
    );
}
