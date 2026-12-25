import { Form, Head, usePage } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { Description, ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import type { SharedProps } from '@/types';

export default function Accept({ token }: { token: string }) {
    const { name } = usePage<SharedProps>().props;

    return (
        <AuthLayout>
            <Head title="Accept invitation" />
            <Form action={`/invitations/${token}`} method="post" className="grid w-full max-w-sm grid-cols-1 gap-8">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Heading>Join {name}</Heading>
                            <Text className="mt-1">You've been invited to create an account.</Text>
                        </div>

                        <Field>
                            <Label>Email</Label>
                            <Description>Enter the email address your invitation was sent to.</Description>
                            <Input
                                type="email"
                                name="email"
                                required
                                autoComplete="email"
                                autoFocus
                                invalid={!!errors.email}
                            />
                            {errors.email && <ErrorMessage>{errors.email}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Name</Label>
                            <Input name="name" required autoComplete="nickname" invalid={!!errors.name} />
                            {errors.name && <ErrorMessage>{errors.name}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Password</Label>
                            <Input
                                type="password"
                                name="password"
                                required
                                minLength={8}
                                autoComplete="new-password"
                                invalid={!!errors.password}
                            />
                            {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                        </Field>

                        <Field>
                            <Label>Confirm password</Label>
                            <Input
                                type="password"
                                name="password_confirmation"
                                required
                                minLength={8}
                                autoComplete="new-password"
                            />
                        </Field>

                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing ? 'Creating account…' : 'Create account'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
