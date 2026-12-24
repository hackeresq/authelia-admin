import { useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import ListInput from '../components/ListInput';
import { Badge, Button, Card, Field, PageHeader, Select, TextInput } from '../components/ui';
import AppLayout from '../layouts/AppLayout';

interface Rule {
    original: number;
    domains: string[];
    policy: string;
    subjects: string[];
    networks: string[];
    resources: string[];
    methods: string[];
    advanced: string[];
}

interface Access {
    default_policy: string;
    rules: Rule[];
    networks: string[];
    version: string;
}

interface Props {
    editable: boolean;
    access?: Access;
    groups?: string[];
    canCheck?: boolean;
}

const policies = [
    { value: 'two_factor', label: 'Two factors' },
    { value: 'one_factor', label: 'One factor (password)' },
    { value: 'bypass', label: 'Bypass (no sign-in)' },
    { value: 'deny', label: 'Deny' },
];

const methods = ['GET', 'HEAD', 'POST', 'PUT', 'PATCH', 'DELETE', 'OPTIONS'];

export default function AccessControl({ editable, access, groups = [], canCheck = false }: Props) {
    if (!editable || !access) {
        return (
            <AppLayout title="Access control">
                <PageHeader title="Access control" />
                <Card className="max-w-2xl p-6 text-sm text-slate-700">
                    configuration.yml isn't plain YAML, so its rules can't be changed here. Edit the{' '}
                    <code className="font-mono">access_control</code> section by hand.
                </Card>
            </AppLayout>
        );
    }

    // A save changes the version, which starts the form over from what was saved.
    return <Editor key={access.version} access={access} groups={groups} canCheck={canCheck} />;
}

function Editor({ access, groups, canCheck }: { access: Access; groups: string[]; canCheck: boolean }) {
    const { rejected } = usePage().flash;
    const { data, setData, put, processing, errors, isDirty } = useForm({
        version: access.version,
        default_policy: access.default_policy || 'deny',
        rules: access.rules,
    });

    const allErrors = errors as Record<string, string | undefined>;

    function save(event: FormEvent) {
        event.preventDefault();
        put('/access-control', { preserveScroll: true });
    }

    function change(index: number, changes: Partial<Rule>) {
        setData(
            'rules',
            data.rules.map((rule, position) => (position === index ? { ...rule, ...changes } : rule)),
        );
    }

    function move(index: number, by: number) {
        const rules = [...data.rules];
        const [rule] = rules.splice(index, 1);
        rules.splice(index + by, 0, rule);
        setData('rules', rules);
    }

    function add() {
        setData('rules', [
            ...data.rules,
            {
                original: -1,
                domains: [],
                policy: 'two_factor',
                subjects: [],
                networks: [],
                resources: [],
                methods: [],
                advanced: [],
            },
        ]);
    }

    return (
        <AppLayout title="Access control">
            <PageHeader
                title="Access control"
                description="What Authelia asks of a visitor to each site it protects. It uses the first rule that matches a request, from top to bottom, and the default policy when none does."
            />

            {Array.isArray(rejected) && (
                <div
                    role="alert"
                    className="mb-6 rounded-lg bg-red-50 p-4 text-sm text-red-800 ring-1 ring-red-200 ring-inset"
                >
                    <p className="font-semibold">Authelia wouldn't accept these rules, so nothing changed:</p>
                    <ul className="mt-1 list-disc pl-5">
                        {rejected.map((problem) => (
                            <li key={String(problem)}>{String(problem)}</li>
                        ))}
                    </ul>
                </div>
            )}

            <form onSubmit={save} className="space-y-4">
                {data.rules.map((rule, index) => (
                    <Card key={`${rule.original}-${index}`} className="p-5">
                        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                            <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900">
                                Rule {index + 1}
                                {rule.advanced.length > 0 && <Badge>Written by hand</Badge>}
                                {rule.original < 0 && <Badge tone="indigo">New</Badge>}
                            </h2>
                            <div className="flex gap-2">
                                <Button
                                    type="button"
                                    variant="secondary"
                                    disabled={index === 0}
                                    disabledReason="This is already the first rule."
                                    onClick={() => move(index, -1)}
                                >
                                    Move up
                                </Button>
                                <Button
                                    type="button"
                                    variant="secondary"
                                    disabled={index === data.rules.length - 1}
                                    disabledReason="This is already the last rule."
                                    onClick={() => move(index, 1)}
                                >
                                    Move down
                                </Button>
                                <Button
                                    type="button"
                                    variant="danger"
                                    onClick={() =>
                                        setData(
                                            'rules',
                                            data.rules.filter((_, position) => position !== index),
                                        )
                                    }
                                >
                                    Delete
                                </Button>
                            </div>
                        </div>

                        {rule.advanced.length > 0 ? (
                            <p className="text-sm text-slate-700">
                                This rule uses settings a form can't show ({rule.advanced.join(', ')}), so it stays
                                exactly as it's written in configuration.yml. You can still move or delete it. It
                                applies <span className="font-medium">{rule.policy}</span>
                                {rule.domains.length > 0 && (
                                    <>
                                        {' '}
                                        to <span className="font-mono">{rule.domains.join(', ')}</span>
                                    </>
                                )}
                                .
                            </p>
                        ) : (
                            <div className="grid gap-5 lg:grid-cols-2">
                                <div>
                                    <span className="block text-sm font-medium text-slate-800">Domains</span>
                                    <span className="mt-0.5 block text-sm text-slate-500">
                                        Sites this rule covers. <code className="font-mono">*.example.com</code> covers
                                        every subdomain.
                                    </span>
                                    <div className="mt-1.5">
                                        <ListInput
                                            values={rule.domains}
                                            onChange={(domains) => change(index, { domains })}
                                            placeholder="app.example.com"
                                            errors={rule.domains.map(
                                                (_, item) => allErrors[`rules.${index}.domains.${item}`],
                                            )}
                                        />
                                    </div>
                                    {allErrors[`rules.${index}.domains`] && (
                                        <p className="mt-1.5 text-sm text-red-600">
                                            {allErrors[`rules.${index}.domains`]}
                                        </p>
                                    )}
                                </div>

                                <div className="space-y-5">
                                    <Field label="Policy" error={allErrors[`rules.${index}.policy`]}>
                                        <Select
                                            value={rule.policy}
                                            onChange={(event) => change(index, { policy: event.target.value })}
                                        >
                                            {policies.map((policy) => (
                                                <option key={policy.value} value={policy.value}>
                                                    {policy.label}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <div>
                                        <span className="block text-sm font-medium text-slate-800">Only for</span>
                                        <span className="mt-0.5 block text-sm text-slate-500">
                                            Users or groups this rule applies to, as{' '}
                                            <code className="font-mono">user:jane</code> or{' '}
                                            <code className="font-mono">group:family</code>. Leave empty for everyone.
                                        </span>
                                        <div className="mt-1.5">
                                            <ListInput
                                                values={rule.subjects}
                                                onChange={(subjects) => change(index, { subjects })}
                                                placeholder="group:family"
                                                suggestions={groups.map((group) => `group:${group}`)}
                                                errors={rule.subjects.map(
                                                    (_, item) => allErrors[`rules.${index}.subjects.${item}`],
                                                )}
                                            />
                                        </div>
                                    </div>
                                </div>

                                <details
                                    className="lg:col-span-2"
                                    open={rule.networks.length + rule.resources.length + rule.methods.length > 0}
                                >
                                    <summary className="cursor-pointer text-sm font-medium text-indigo-700">
                                        Narrow by network, path, or method
                                    </summary>
                                    <div className="mt-4 grid gap-5 lg:grid-cols-2">
                                        <div>
                                            <span className="block text-sm font-medium text-slate-800">Networks</span>
                                            <span className="mt-0.5 block text-sm text-slate-500">
                                                Where the visitor comes from, as a network like{' '}
                                                <code className="font-mono">192.168.1.0/24</code>.
                                            </span>
                                            <div className="mt-1.5">
                                                <ListInput
                                                    values={rule.networks}
                                                    onChange={(networks) => change(index, { networks })}
                                                    placeholder="192.168.1.0/24"
                                                    suggestions={access.networks}
                                                />
                                            </div>
                                        </div>
                                        <div>
                                            <span className="block text-sm font-medium text-slate-800">Paths</span>
                                            <span className="mt-0.5 block text-sm text-slate-500">
                                                Regular expressions the path must match, like{' '}
                                                <code className="font-mono">^/api/.*$</code>.
                                            </span>
                                            <div className="mt-1.5">
                                                <ListInput
                                                    values={rule.resources}
                                                    onChange={(resources) => change(index, { resources })}
                                                    placeholder="^/api/.*$"
                                                    errors={rule.resources.map(
                                                        (_, item) => allErrors[`rules.${index}.resources.${item}`],
                                                    )}
                                                />
                                            </div>
                                        </div>
                                        <fieldset className="lg:col-span-2">
                                            <legend className="text-sm font-medium text-slate-800">Methods</legend>
                                            <div className="mt-2 flex flex-wrap gap-x-4 gap-y-2">
                                                {methods.map((method) => (
                                                    <label
                                                        key={method}
                                                        className="flex items-center gap-1.5 text-sm text-slate-700"
                                                    >
                                                        <input
                                                            type="checkbox"
                                                            className="size-4 rounded border-slate-300 text-indigo-600"
                                                            checked={rule.methods.includes(method)}
                                                            onChange={(event) =>
                                                                change(index, {
                                                                    methods: methods.filter((other) =>
                                                                        other === method
                                                                            ? event.target.checked
                                                                            : rule.methods.includes(other),
                                                                    ),
                                                                })
                                                            }
                                                        />
                                                        {method}
                                                    </label>
                                                ))}
                                            </div>
                                        </fieldset>
                                    </div>
                                </details>
                            </div>
                        )}
                    </Card>
                ))}

                <Button type="button" variant="secondary" onClick={add}>
                    Add a rule
                </Button>

                <Card className="max-w-2xl p-5">
                    <Field
                        label="Default policy"
                        error={errors.default_policy}
                        hint="For requests no rule matches. Deny is the safe choice once you have rules."
                    >
                        <Select
                            value={data.default_policy}
                            onChange={(event) => setData('default_policy', event.target.value)}
                        >
                            {policies.map((policy) => (
                                <option key={policy.value} value={policy.value}>
                                    {policy.label}
                                </option>
                            ))}
                        </Select>
                    </Field>
                </Card>

                <div className="flex flex-wrap items-center gap-3">
                    <Button
                        type="submit"
                        disabled={processing || !isDirty}
                        disabledReason={processing ? undefined : "There's nothing to save. Change a rule first."}
                    >
                        {processing ? 'Working...' : 'Save and restart Authelia'}
                    </Button>
                    {isDirty && <span className="text-sm text-amber-700">You have unsaved changes.</span>}
                </div>
            </form>

            {canCheck && <PolicyCheck />}
        </AppLayout>
    );
}

function PolicyCheck() {
    const { policyCheck } = usePage().flash;
    const { data, setData, post, processing, errors } = useForm({ url: '', username: '', method: 'GET', ip: '' });

    function check(event: FormEvent) {
        event.preventDefault();
        post('/access-control/checks', { preserveScroll: true });
    }

    return (
        <Card className="mt-10 p-5">
            <h2 className="text-sm font-semibold text-slate-900">Try a request</h2>
            <p className="mt-0.5 text-sm text-slate-600">
                Asks Authelia which of the saved rules a request matches. Save your changes first to try them.
            </p>
            <form onSubmit={check} className="mt-4 grid items-start gap-4 lg:grid-cols-[2fr_1fr_7rem_1fr_auto]">
                <Field label="URL" error={errors.url}>
                    <TextInput
                        value={data.url}
                        onChange={(event) => setData('url', event.target.value.trim())}
                        placeholder="https://app.example.com/"
                        required
                    />
                </Field>
                <Field label="As user (optional)" error={errors.username}>
                    <TextInput
                        value={data.username}
                        onChange={(event) => setData('username', event.target.value.trim())}
                    />
                </Field>
                <Field label="Method" error={errors.method}>
                    <Select value={data.method} onChange={(event) => setData('method', event.target.value)}>
                        {methods.map((method) => (
                            <option key={method}>{method}</option>
                        ))}
                    </Select>
                </Field>
                <Field label="From IP (optional)" error={errors.ip}>
                    <TextInput value={data.ip} onChange={(event) => setData('ip', event.target.value.trim())} />
                </Field>
                <Button type="submit" variant="secondary" disabled={processing} className="lg:mt-6.5">
                    Check
                </Button>
            </form>
            {typeof policyCheck === 'string' && (
                <pre className="mt-4 overflow-x-auto rounded-md bg-slate-50 p-4 font-mono text-xs text-slate-800 ring-1 ring-slate-200">
                    {policyCheck}
                </pre>
            )}
        </Card>
    );
}
