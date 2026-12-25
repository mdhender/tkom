import { Head } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Heading } from '@/components/catalyst/heading';
import { Strong, Text, TextLink } from '@/components/catalyst/text';

export default function Unavailable({ message }: { message: string }) {
    return (
        <AuthLayout>
            <Head title="Invitation unavailable" />
            <div className="grid w-full max-w-sm grid-cols-1 gap-4">
                <Heading>Invitation unavailable</Heading>
                <Text>{message} Ask an administrator for a new invitation.</Text>
                <Text>
                    Already have an account?{' '}
                    <TextLink href="/login">
                        <Strong>Sign in</Strong>
                    </TextLink>
                </Text>
            </div>
        </AuthLayout>
    );
}
