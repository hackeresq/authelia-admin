import { router } from '@inertiajs/react';
import type { SecondFactors as Factors, User } from '../types';
import { Button, Card } from './ui';

interface Props {
    user: User;
    factors?: Factors;
    canReset: boolean;
}

function when(value: string | null) {
    return value ? new Date(value).toLocaleDateString() : 'never';
}

/** Shows a user's registered second factors and removes them after a lost device. */
export default function SecondFactors({ user, factors, canReset }: Props) {
    function remove(factor: 'totp' | 'passkeys', label: string) {
        if (confirm(`Remove the ${label} of ${user.username}? They'll need to register again.`)) {
            router.delete(`/users/${encodeURIComponent(user.username)}/second-factors/${factor}`, {
                preserveScroll: true,
            });
        }
    }

    const hasTotp = factors ? factors.totp !== null : true;
    const hasPasskeys = factors ? factors.passkeys.length > 0 : true;

    return (
        <Card className="mt-10 max-w-2xl divide-y divide-slate-100">
            <div className="p-5">
                <h2 className="text-sm font-semibold text-slate-900">Second factors</h2>
                <p className="mt-0.5 text-sm text-slate-600">
                    Remove these when a user loses their phone or security key, so they can register a new one.
                </p>
                {!factors && (
                    <p className="mt-2 text-sm text-slate-600">
                        Authelia's database can't be read from here, so this can't show what {user.username} has
                        registered.
                    </p>
                )}
                {!canReset && (
                    <p className="mt-2 text-sm text-slate-600">
                        Removing them needs access to Authelia's container. Without it, run{' '}
                        <code className="font-mono text-xs">authelia storage user totp delete {user.username}</code> or{' '}
                        <code className="font-mono text-xs">
                            authelia storage user webauthn delete {user.username} --all
                        </code>{' '}
                        in that container.
                    </p>
                )}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-4 p-5">
                <div>
                    <h3 className="text-sm font-medium text-slate-900">One-time password</h3>
                    <p className="text-sm text-slate-600">
                        {!factors
                            ? 'An authenticator app.'
                            : factors.totp
                              ? `Registered ${when(factors.totp.created_at)}, last used ${when(factors.totp.last_used_at)}.`
                              : 'Not registered.'}
                    </p>
                </div>
                {canReset && hasTotp && (
                    <Button type="button" variant="danger" onClick={() => remove('totp', 'one-time password')}>
                        Remove
                    </Button>
                )}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-4 p-5">
                <div>
                    <h3 className="text-sm font-medium text-slate-900">Passkeys and security keys</h3>
                    {!factors ? (
                        <p className="text-sm text-slate-600">WebAuthn credentials.</p>
                    ) : factors.passkeys.length === 0 ? (
                        <p className="text-sm text-slate-600">None registered.</p>
                    ) : (
                        <ul className="text-sm text-slate-600">
                            {factors.passkeys.map((passkey) => (
                                <li key={passkey.description}>
                                    <span className="font-medium text-slate-800">{passkey.description}</span>,
                                    registered {when(passkey.created_at)}, last used {when(passkey.last_used_at)}
                                </li>
                            ))}
                        </ul>
                    )}
                </div>
                {canReset && hasPasskeys && (
                    <Button type="button" variant="danger" onClick={() => remove('passkeys', 'passkeys')}>
                        Remove all
                    </Button>
                )}
            </div>
        </Card>
    );
}
