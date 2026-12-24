import { Link } from '@inertiajs/react';
import type { ButtonHTMLAttributes, ComponentProps, InputHTMLAttributes, ReactNode, SelectHTMLAttributes } from 'react';

const buttonStyles = {
    primary: 'bg-indigo-600 text-white hover:bg-indigo-500 focus-visible:outline-indigo-600',
    secondary: 'bg-white text-slate-700 ring-1 ring-inset ring-slate-300 hover:bg-slate-50',
    danger: 'bg-white text-red-700 ring-1 ring-inset ring-red-200 hover:bg-red-50',
};

const buttonBase =
    'inline-flex items-center justify-center gap-2 rounded-md px-3.5 py-2 text-sm font-medium shadow-xs transition focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-not-allowed disabled:opacity-60';

type Variant = keyof typeof buttonStyles;

/**
 * Explains why a control is disabled, in a tooltip shown on hover. The
 * disabled control ignores the pointer, so hovering reaches this wrapper in
 * every browser.
 */
function WithReason({
    reason,
    block = false,
    children,
}: {
    reason?: string | false;
    block?: boolean;
    children: ReactNode;
}) {
    if (!reason) {
        return children;
    }

    return (
        <span className={`group relative cursor-not-allowed ${block ? 'block' : 'inline-flex'}`}>
            {children}
            <span
                role="tooltip"
                className="pointer-events-none absolute bottom-full left-0 z-10 mb-1.5 hidden w-max max-w-xs rounded-md bg-slate-900 px-2.5 py-1.5 text-left text-xs font-normal text-white shadow-lg group-hover:block"
            >
                {reason}
            </span>
        </span>
    );
}

/** Props for a control that can say why it's disabled. */
interface Explained {
    /** Why the control is disabled, shown as a tooltip while it is. */
    disabledReason?: string;
}

export function Button({
    variant = 'primary',
    className = '',
    disabledReason,
    ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & Explained & { variant?: Variant }) {
    const reason = props.disabled && disabledReason;

    return (
        <WithReason reason={reason}>
            <button
                className={`${buttonBase} ${buttonStyles[variant]} ${reason ? 'pointer-events-none' : ''} ${className}`}
                {...props}
            />
        </WithReason>
    );
}

export function ButtonLink({
    variant = 'primary',
    className = '',
    ...props
}: ComponentProps<typeof Link> & { variant?: Variant }) {
    return <Link className={`${buttonBase} ${buttonStyles[variant]} ${className}`} {...props} />;
}

export function Card({ children, className = '' }: { children: ReactNode; className?: string }) {
    return <div className={`rounded-lg bg-white shadow-xs ring-1 ring-slate-200 ${className}`}>{children}</div>;
}

export function Badge({
    children,
    tone = 'slate',
}: {
    children: ReactNode;
    tone?: 'slate' | 'indigo' | 'red' | 'green';
}) {
    const tones = {
        slate: 'bg-slate-100 text-slate-700',
        indigo: 'bg-indigo-50 text-indigo-700',
        red: 'bg-red-50 text-red-700',
        green: 'bg-green-50 text-green-700',
    };

    return (
        <span className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${tones[tone]}`}>
            {children}
        </span>
    );
}

export function Field({
    label,
    error,
    hint,
    children,
}: {
    label: string;
    error?: string;
    hint?: ReactNode;
    children: ReactNode;
}) {
    return (
        <label className="block">
            <span className="block text-sm font-medium text-slate-800">{label}</span>
            {hint && <span className="mt-0.5 block text-sm text-slate-500">{hint}</span>}
            <span className="mt-1.5 block">{children}</span>
            {error && <span className="mt-1.5 block text-sm text-red-600">{error}</span>}
        </label>
    );
}

const inputStyles =
    'block w-full rounded-md border-0 bg-white px-3 py-2 text-sm text-slate-900 shadow-xs ring-1 ring-inset ring-slate-300 placeholder:text-slate-400 focus:ring-2 focus:ring-inset focus:ring-indigo-600 disabled:bg-slate-50 disabled:text-slate-500';

export function TextInput({ disabledReason, ...props }: InputHTMLAttributes<HTMLInputElement> & Explained) {
    const reason = props.disabled && disabledReason;

    return (
        <WithReason reason={reason} block>
            <input
                {...props}
                className={`${inputStyles} ${reason ? 'pointer-events-none' : ''} ${props.className ?? ''}`}
            />
        </WithReason>
    );
}

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
    return <select {...props} className={`${inputStyles} ${props.className ?? ''}`} />;
}

export function Checkbox({
    label,
    hint,
    disabledReason,
    ...props
}: InputHTMLAttributes<HTMLInputElement> & Explained & { label: string; hint?: string }) {
    const reason = props.disabled && disabledReason;

    return (
        <WithReason reason={reason}>
            <label className={`flex items-start gap-3 ${reason ? 'pointer-events-none' : ''}`}>
                <input
                    type="checkbox"
                    {...props}
                    className="mt-0.5 size-4 shrink-0 rounded border-slate-300 text-indigo-600 focus:ring-indigo-600 disabled:opacity-60"
                />
                <span>
                    <span
                        className={`block text-sm font-medium ${props.disabled ? 'text-slate-500' : 'text-slate-800'}`}
                    >
                        {label}
                    </span>
                    {hint && <span className="block text-sm text-slate-500">{hint}</span>}
                </span>
            </label>
        </WithReason>
    );
}

export function PageHeader({
    title,
    description,
    action,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
}) {
    return (
        <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
            <div>
                <h1 className="text-2xl font-semibold tracking-tight text-slate-900">{title}</h1>
                {description && <p className="mt-1 text-sm text-slate-600">{description}</p>}
            </div>
            {action}
        </div>
    );
}
