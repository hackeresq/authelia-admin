import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import { Button, TextInput } from './ui';

interface Props {
    values: string[];
    onChange: (values: string[]) => void;
    placeholder?: string;
    suggestions?: string[];
    errors?: (string | undefined)[];
    addLabel?: string;
}

/** Edits a list of short text values, such as groups or redirect URIs. */
export default function ListInput({
    values,
    onChange,
    placeholder,
    suggestions = [],
    errors = [],
    addLabel = 'Add',
}: Props) {
    const [draft, setDraft] = useState('');

    function add(value: string) {
        const trimmed = value.trim();
        if (trimmed !== '' && !values.includes(trimmed)) {
            onChange([...values, trimmed]);
        }
        setDraft('');
    }

    function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        if (event.key === 'Enter') {
            event.preventDefault();
            add(draft);
        }
    }

    const unused = suggestions.filter((suggestion) => !values.includes(suggestion));

    return (
        <div className="space-y-2">
            {values.length > 0 && (
                <ul className="space-y-1.5">
                    {values.map((value, index) => (
                        <li key={value}>
                            <div className="flex items-center justify-between gap-3 rounded-md bg-slate-50 px-3 py-1.5 text-sm ring-1 ring-slate-200">
                                <span className="break-all font-mono text-slate-800">{value}</span>
                                <button
                                    type="button"
                                    className="shrink-0 text-slate-500 hover:text-red-600"
                                    onClick={() => onChange(values.filter((other) => other !== value))}
                                    aria-label={`Remove ${value}`}
                                >
                                    Remove
                                </button>
                            </div>
                            {errors[index] && <p className="mt-1 text-sm text-red-600">{errors[index]}</p>}
                        </li>
                    ))}
                </ul>
            )}

            <div className="flex gap-2">
                <TextInput
                    value={draft}
                    placeholder={placeholder}
                    onChange={(event) => setDraft(event.target.value)}
                    onKeyDown={onKeyDown}
                    onBlur={() => add(draft)}
                />
                <Button type="button" variant="secondary" onClick={() => add(draft)}>
                    {addLabel}
                </Button>
            </div>

            {unused.length > 0 && (
                <div className="flex flex-wrap items-center gap-1.5 text-sm text-slate-500">
                    <span>Existing:</span>
                    {unused.map((suggestion) => (
                        <button
                            key={suggestion}
                            type="button"
                            className="rounded-full bg-white px-2 py-0.5 text-xs font-medium text-slate-700 ring-1 ring-slate-300 hover:bg-slate-50"
                            onClick={() => add(suggestion)}
                        >
                            + {suggestion}
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
}
