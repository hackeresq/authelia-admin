import { Link } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-screen flex-col items-center justify-center gap-6 px-6">
            <main className="flex items-center gap-4 text-slate-600">
                <span className="border-r border-slate-300 pr-4 text-lg font-medium text-slate-900">
                    {error.status}
                </span>
                <p className="text-sm">{error.message}</p>
            </main>
            <Link href="/" className="text-sm font-medium text-indigo-600 hover:text-indigo-500">
                Back to the dashboard
            </Link>
        </div>
    );
}
