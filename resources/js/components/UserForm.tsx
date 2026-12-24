import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import type { User } from '../types';
import ListInput from './ListInput';
import { Button, ButtonLink, Card, Checkbox, Field, TextInput } from './ui';

interface Props {
    user?: User;
    groups: string[];
    adminGroup: string;
    isSelf?: boolean;
}

export default function UserForm({ user, groups, adminGroup, isSelf = false }: Props) {
    const { data, setData, post, put, processing, errors } = useForm({
        username: user?.username ?? '',
        display_name: user?.display_name ?? '',
        email: user?.email ?? '',
        groups: user?.groups ?? [],
        disabled: user?.disabled ?? false,
        password: '',
        password_confirmation: '',
    });

    const allErrors = errors as Record<string, string | undefined>;

    function submit(event: FormEvent) {
        event.preventDefault();

        if (user) {
            put(`/users/${encodeURIComponent(user.username)}`);
        } else {
            post('/users');
        }
    }

    return (
        <form onSubmit={submit} className="max-w-2xl space-y-6">
            <Card className="space-y-4 p-6">
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field
                        label="Username"
                        error={errors.username}
                        hint={
                            user
                                ? "A username can't be changed."
                                : 'Lowercase letters, digits, dots, dashes, and underscores.'
                        }
                    >
                        <TextInput
                            value={data.username}
                            onChange={(event) => setData('username', event.target.value)}
                            disabled={user !== undefined}
                            disabledReason="A username can't be changed. Other applications know the user by it."
                            autoComplete="off"
                            required
                        />
                    </Field>
                    <Field
                        label="Display name"
                        error={errors.display_name}
                        hint="Shown to the user and to applications."
                    >
                        <TextInput
                            value={data.display_name}
                            onChange={(event) => setData('display_name', event.target.value)}
                            autoComplete="off"
                            required
                        />
                    </Field>
                </div>
                <Field label="Email" error={errors.email}>
                    <TextInput
                        type="email"
                        value={data.email}
                        onChange={(event) => setData('email', event.target.value)}
                        autoComplete="off"
                        required
                    />
                </Field>
            </Card>

            <Card className="space-y-4 p-6">
                <div>
                    <span className="block text-sm font-medium text-slate-800">Groups</span>
                    <span className="mt-0.5 block text-sm text-slate-500">
                        Members of <code className="font-mono">{adminGroup}</code> may sign in to this admin.
                    </span>
                    <div className="mt-1.5">
                        <ListInput
                            values={data.groups}
                            onChange={(values) => setData('groups', values)}
                            suggestions={groups}
                            placeholder="Group name"
                            errors={data.groups.map((_, index) => allErrors[`groups.${index}`])}
                        />
                    </div>
                    {errors.groups && <p className="mt-1.5 text-sm text-red-600">{errors.groups}</p>}
                </div>

                <div>
                    <Checkbox
                        label="Disabled"
                        hint="A disabled user can't sign in to anything Authelia protects."
                        checked={data.disabled}
                        disabled={isSelf}
                        disabledReason="You can't disable your own account. Ask another administrator to."
                        onChange={(event) => setData('disabled', event.target.checked)}
                    />
                    {errors.disabled && <p className="mt-1.5 text-sm text-red-600">{errors.disabled}</p>}
                </div>
            </Card>

            <Card className="space-y-4 p-6">
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field
                        label={user ? 'New password' : 'Password'}
                        error={errors.password}
                        hint={user ? 'Leave empty to keep the current one.' : 'At least 8 characters.'}
                    >
                        <TextInput
                            type="password"
                            value={data.password}
                            onChange={(event) => setData('password', event.target.value)}
                            autoComplete="new-password"
                            required={!user}
                        />
                    </Field>
                    <Field label="Confirm password" hint="Type it once more.">
                        <TextInput
                            type="password"
                            value={data.password_confirmation}
                            onChange={(event) => setData('password_confirmation', event.target.value)}
                            autoComplete="new-password"
                            required={!user}
                        />
                    </Field>
                </div>
            </Card>

            <div className="flex gap-3">
                <Button type="submit" disabled={processing}>
                    {user ? 'Save changes' : 'Create user'}
                </Button>
                <ButtonLink href="/users" variant="secondary">
                    Cancel
                </ButtonLink>
            </div>
        </form>
    );
}
