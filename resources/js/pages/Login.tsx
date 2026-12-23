import { Form, usePage } from '@inertiajs/react';
import { Button, Card, Field, TextInput } from '../components/ui';
import GuestLayout from '../layouts/GuestLayout';

interface Props {
    throughAuthelia: boolean;
    passwordAllowed: boolean;
}

export default function Login({ throughAuthelia, passwordAllowed }: Props) {
    const { error } = usePage().flash;

    return (
        <GuestLayout title="Sign in">
            <Card className="p-6">
                <h1 className="text-lg font-semibold text-slate-900">Sign in</h1>
                <p className="mt-1 text-sm text-slate-600">Use the Authelia account of an administrator.</p>

                {typeof error === 'string' && (
                    <p
                        role="alert"
                        className="mt-4 rounded-md bg-red-50 px-3 py-2 text-sm text-red-800 ring-1 ring-red-200"
                    >
                        {error}
                    </p>
                )}

                {throughAuthelia && (
                    <a
                        href="/auth/authelia"
                        className="mt-6 flex w-full items-center justify-center rounded-md bg-indigo-600 px-3.5 py-2 text-sm font-medium text-white shadow-xs hover:bg-indigo-500"
                    >
                        Sign in through Authelia
                    </a>
                )}

                {throughAuthelia && passwordAllowed && (
                    <p className="mt-6 border-t border-slate-200 pt-4 text-sm text-slate-600">
                        Or sign in with your password, which works even when Authelia is down.
                    </p>
                )}

                {passwordAllowed && (
                    <Form action="/login" method="post" resetOnError={['password']} className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Username" error={errors.username}>
                                    <TextInput
                                        name="username"
                                        autoComplete="username"
                                        autoFocus={!throughAuthelia}
                                        required
                                    />
                                </Field>
                                <Field label="Password" error={errors.password}>
                                    <TextInput
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                    />
                                </Field>
                                <Button
                                    type="submit"
                                    variant={throughAuthelia ? 'secondary' : 'primary'}
                                    disabled={processing}
                                    className="w-full"
                                >
                                    {processing ? 'Signing in...' : 'Sign in with password'}
                                </Button>
                            </>
                        )}
                    </Form>
                )}
            </Card>
        </GuestLayout>
    );
}
