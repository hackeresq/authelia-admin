import { Card } from '../components/ui';
import GuestLayout from '../layouts/GuestLayout';

export default function Incompatible({ reason }: { reason: string }) {
    return (
        <GuestLayout title="Can't manage this Authelia" wide>
            <Card className="p-6">
                <h1 className="text-lg font-semibold text-slate-900">This Authelia can't be managed yet</h1>
                <p className="mt-2 text-sm break-words text-slate-700">{reason}</p>
                <p className="mt-4 text-sm text-slate-600">Reload this page once that's changed.</p>
            </Card>
        </GuestLayout>
    );
}
