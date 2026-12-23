import UserForm from '../../components/UserForm';
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { User } from '../../types';

interface Props {
    user: User;
    groups: string[];
    adminGroup: string;
    isSelf: boolean;
}

export default function Edit({ user, groups, adminGroup, isSelf }: Props) {
    return (
        <AppLayout title={user.username}>
            <PageHeader
                title={user.display_name || user.username}
                description={isSelf ? 'This is your own account.' : undefined}
            />
            <UserForm user={user} groups={groups} adminGroup={adminGroup} isSelf={isSelf} />
        </AppLayout>
    );
}
