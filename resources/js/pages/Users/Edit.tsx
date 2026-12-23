import SecondFactors from '../../components/SecondFactors';
import UserForm from '../../components/UserForm';
import { PageHeader } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { SecondFactors as Factors, User } from '../../types';

interface Props {
    user: User;
    groups: string[];
    adminGroup: string;
    isSelf: boolean;
    secondFactors?: Factors;
    canResetSecondFactors: boolean;
}

export default function Edit({ user, groups, adminGroup, isSelf, secondFactors, canResetSecondFactors }: Props) {
    return (
        <AppLayout title={user.username}>
            <PageHeader
                title={user.display_name || user.username}
                description={isSelf ? 'This is your own account.' : undefined}
            />
            <UserForm user={user} groups={groups} adminGroup={adminGroup} isSelf={isSelf} />
            <SecondFactors user={user} factors={secondFactors} canReset={canResetSecondFactors} />
        </AppLayout>
    );
}
