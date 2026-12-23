import ClientForm from '../../components/ClientForm';
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { ClientOptions } from '../../types';

export default function Create(options: ClientOptions) {
    return (
        <AppLayout title="New client">
            <PageHeader
                title="New client"
                description="A confidential client gets a secret, which you'll see once after you create it."
            />
            <ClientForm options={options} />
        </AppLayout>
    );
}
