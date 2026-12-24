import { router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent } from 'react';
import type { Client } from '../types';
import ClientLogo from './ClientLogo';
import { Button, Card, TextInput } from './ui';

interface Icon {
    name: string;
    reference: string;
}

/** Sets a client's logo from an uploaded image or the selfh.st icon collection. */
export default function LogoCard({ client, iconLookup }: { client: Client; iconLookup: boolean }) {
    const errors = usePage().props.errors as Record<string, string | undefined>;
    const file = useRef<HTMLInputElement>(null);
    const [query, setQuery] = useState('');
    const [icons, setIcons] = useState<Icon[]>([]);
    const [unreachable, setUnreachable] = useState(false);
    const [working, setWorking] = useState(false);

    useEffect(() => {
        if (query.trim().length < 2) {
            setIcons([]);

            return;
        }

        const controller = new AbortController();
        const timer = setTimeout(() => {
            fetch(`/icons?q=${encodeURIComponent(query)}`, {
                signal: controller.signal,
                headers: { Accept: 'application/json' },
            })
                .then((response) => response.json())
                .then((found: { icons: Icon[]; unreachable?: boolean }) => {
                    setIcons(found.icons);
                    setUnreachable(found.unreachable === true);
                })
                .catch(() => undefined);
        }, 250);

        return () => {
            clearTimeout(timer);
            controller.abort();
        };
    }, [query]);

    const options = {
        preserveScroll: true,
        onStart: () => setWorking(true),
        onFinish: () => setWorking(false),
        onSuccess: () => setQuery(''),
    };

    function upload(event: ChangeEvent<HTMLInputElement>) {
        const logo = event.target.files?.[0];
        if (logo) {
            router.post(`/clients/${client.id}/logo`, { logo }, { ...options, forceFormData: true });
        }
        event.target.value = '';
    }

    return (
        <Card className="mb-6 max-w-2xl p-5">
            <div className="flex items-center gap-4">
                <ClientLogo client={client} size="large" />
                <div className="min-w-0 flex-1">
                    <h2 className="text-sm font-semibold text-slate-900">Logo</h2>
                    <p className="text-sm text-slate-600">
                        Shown beside this client here. Authelia doesn't use it. A PNG, JPEG, or WebP image of at most
                        512 KB.
                    </p>
                </div>
                <div className="flex shrink-0 gap-2">
                    <input
                        ref={file}
                        type="file"
                        accept="image/png,image/jpeg,image/webp,image/gif"
                        className="hidden"
                        onChange={upload}
                    />
                    <Button type="button" variant="secondary" disabled={working} onClick={() => file.current?.click()}>
                        Upload
                    </Button>
                    {client.logo_type !== '' && (
                        <Button
                            type="button"
                            variant="danger"
                            disabled={working}
                            onClick={() => router.delete(`/clients/${client.id}/logo`, options)}
                        >
                            Remove
                        </Button>
                    )}
                </div>
            </div>
            {errors.logo && <p className="mt-3 text-sm text-red-600">{errors.logo}</p>}

            {iconLookup && (
                <div className="mt-4 border-t border-slate-100 pt-4">
                    <label className="block">
                        <span className="block text-sm font-medium text-slate-800">
                            Or find one in the selfh.st icons
                        </span>
                        <span className="mt-0.5 block text-sm text-slate-500">
                            Search by the application's name. The icon is downloaded once and kept here.
                        </span>
                        <span className="mt-1.5 block">
                            <TextInput
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                placeholder={client.name}
                                autoComplete="off"
                            />
                        </span>
                    </label>
                    {errors.icon && <p className="mt-1.5 text-sm text-red-600">{errors.icon}</p>}
                    {unreachable && (
                        <p className="mt-1.5 text-sm text-slate-600">
                            The icon collection couldn't be reached from this machine. Upload an image instead.
                        </p>
                    )}
                    {icons.length > 0 && (
                        <div className="mt-2 flex flex-wrap gap-1.5">
                            {icons.map((icon) => (
                                <button
                                    key={icon.reference}
                                    type="button"
                                    disabled={working}
                                    onClick={() =>
                                        router.post(`/clients/${client.id}/logo`, { icon: icon.reference }, options)
                                    }
                                    className="rounded-full bg-white px-3 py-1 text-sm font-medium text-slate-700 ring-1 ring-slate-300 hover:bg-slate-50"
                                >
                                    {icon.name}
                                </button>
                            ))}
                        </div>
                    )}
                    {query.trim().length >= 2 && icons.length === 0 && !unreachable && (
                        <p className="mt-1.5 text-sm text-slate-600">No icon matches.</p>
                    )}
                </div>
            )}
        </Card>
    );
}
