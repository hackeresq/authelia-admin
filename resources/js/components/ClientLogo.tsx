import type { Client } from '../types';

const sizes = { small: 'size-8 text-sm', medium: 'size-11 text-lg', large: 'size-16 text-2xl' };

/** A client's logo, or the first letter of its name when it has none. */
export default function ClientLogo({ client, size = 'medium' }: { client: Client; size?: keyof typeof sizes }) {
    if (client.logo_type !== '') {
        return (
            <img
                src={`/clients/${client.id}/logo?v=${encodeURIComponent(client.updated_at)}`}
                alt=""
                className={`${sizes[size]} shrink-0 rounded-lg bg-white object-contain`}
            />
        );
    }

    return (
        <span
            aria-hidden="true"
            className={`${sizes[size]} grid shrink-0 place-items-center rounded-lg bg-slate-100 font-semibold text-slate-500 uppercase`}
        >
            {client.name.charAt(0)}
        </span>
    );
}
