import UserForm from '../../components/UserForm';
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    groups: string[];
    adminGroup: string;
}

export default function Create({ groups, adminGroup }: Props) {
    return (
        <AppLayout title="New user">
            <PageHeader title="New user" />
            <UserForm groups={groups} adminGroup={adminGroup} />
        </AppLayout>
    );
}
