import { router } from '@inertiajs/react';
import { Button, Card, PageHeader } from '../components/ui';
import AppLayout from '../layouts/AppLayout';

interface Props {
    available: boolean;
    contents: string;
    sendsMail: boolean;
    writtenAt?: string;
}

export default function Notifications({ available, contents, sendsMail, writtenAt }: Props) {
    return (
        <AppLayout title="Notifications">
            <PageHeader
                title="Notifications"
                description="Authelia emails users a code or link when they register a second factor or reset their password. Without a mail server, it writes the latest email to a file instead, which you can read here and pass on."
                action={
                    available && (
                        <Button variant="secondary" onClick={() => router.reload()}>
                            Refresh
                        </Button>
                    )
                }
            />

            {!available ? (
                <Card className="p-6 text-sm text-slate-700">
                    {sendsMail
                        ? 'Authelia sends its email through a mail server, so there is nothing to read here.'
                        : "Authelia's notification file is outside the directory shared with this application."}
                </Card>
            ) : contents === '' ? (
                <Card className="p-6 text-sm text-slate-700">
                    Authelia hasn't written an email yet. One appears when a user starts registering a second factor or
                    resets their password.
                </Card>
            ) : (
                <Card className="overflow-hidden">
                    {writtenAt && (
                        <p className="border-b border-slate-100 px-5 py-3 text-sm text-slate-600">
                            Written {new Date(writtenAt).toLocaleString()}. Each new email replaces the last one.
                        </p>
                    )}
                    <pre className="overflow-x-auto p-5 font-mono text-sm whitespace-pre-wrap text-slate-800">
                        {contents}
                    </pre>
                </Card>
            )}
        </AppLayout>
    );
}
