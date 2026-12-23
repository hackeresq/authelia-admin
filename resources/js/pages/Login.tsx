import { Form } from '@inertiajs/react';
import { Button, Card, Field, TextInput } from '../components/ui';
import GuestLayout from '../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout title="Sign in">
            <Card className="p-6">
                <h1 className="text-lg font-semibold text-slate-900">Sign in</h1>
                <p className="mt-1 text-sm text-slate-600">Use the Authelia account of an administrator.</p>

                <Form action="/login" method="post" resetOnError={['password']} className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Field label="Username" error={errors.username}>
                                <TextInput name="username" autoComplete="username" autoFocus required />
                            </Field>
                            <Field label="Password" error={errors.password}>
                                <TextInput name="password" type="password" autoComplete="current-password" required />
                            </Field>
                            <Button type="submit" disabled={processing} className="w-full">
                                {processing ? 'Signing in...' : 'Sign in'}
                            </Button>
                        </>
                    )}
                </Form>
            </Card>
        </GuestLayout>
    );
}
