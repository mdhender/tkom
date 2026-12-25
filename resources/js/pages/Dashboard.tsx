import { usePage } from '@inertiajs/react';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

export default function Dashboard() {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Dashboard">
            <Text>Welcome, {auth.user?.name}.</Text>
        </AppLayout>
    );
}
