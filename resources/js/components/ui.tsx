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

export function Button({
    variant = 'primary',
    className = '',
    ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant }) {
    return <button className={`${buttonBase} ${buttonStyles[variant]} ${className}`} {...props} />;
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

export function TextInput(props: InputHTMLAttributes<HTMLInputElement>) {
    return <input {...props} className={`${inputStyles} ${props.className ?? ''}`} />;
}

export function Select(props: SelectHTMLAttributes<HTMLSelectElement>) {
    return <select {...props} className={`${inputStyles} ${props.className ?? ''}`} />;
}

export function Checkbox({
    label,
    hint,
    ...props
}: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string }) {
    return (
        <label className="flex items-start gap-3">
            <input
                type="checkbox"
                {...props}
                className="mt-0.5 size-4 shrink-0 rounded border-slate-300 text-indigo-600 focus:ring-indigo-600"
            />
            <span>
                <span className="block text-sm font-medium text-slate-800">{label}</span>
                {hint && <span className="block text-sm text-slate-500">{hint}</span>}
            </span>
        </label>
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
