import { router } from '@inertiajs/react';
import { useState } from 'react';
import type { Notice } from '../types';
import { Button } from './ui';

/** Lists what in Authelia's own setup keeps this application from working as expected. */
export default function Notices({ notices }: { notices: Notice[] }) {
    const [importing, setImporting] = useState(false);

    function importClients() {
        router.post('/client-imports', {}, { onStart: () => setImporting(true), onFinish: () => setImporting(false) });
    }

    if (notices.length === 0) {
        return null;
    }

    return (
        <div className="mb-6 space-y-3">
            {notices.map((notice) => (
                <div key={notice.title} className="rounded-lg bg-amber-50 p-4 ring-1 ring-amber-200 ring-inset">
                    <h2 className="text-sm font-semibold text-amber-950">{notice.title}</h2>
                    <p className="mt-1 text-sm break-words text-amber-900">{notice.detail}</p>
                    {notice.import && (
                        <Button type="button" className="mt-3" onClick={importClients} disabled={importing}>
                            {importing ? 'Importing...' : 'Import clients'}
                        </Button>
                    )}
                </div>
            ))}
        </div>
    );
}
