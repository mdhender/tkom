import { Form, Head, usePage } from '@inertiajs/react';
import { AuthLayout } from '@/components/catalyst/auth-layout';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { ErrorMessage, Field, Label } from '@/components/catalyst/fieldset';
import { Heading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import type { SharedProps } from '@/types';

export default function Login() {
    const { name, status } = usePage<SharedProps>().props;

    return (
        <AuthLayout>
            <Head title="Sign in" />
            <Form action="/login" method="post" className="grid w-full max-w-sm grid-cols-1 gap-8">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <Heading>Sign in to {name}</Heading>
                            <Text className="mt-1">Accounts are by invitation only.</Text>
                        </div>

                        {typeof status === 'string' && status.length > 0 && (
                            <div className="rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                                {status}
                            </div>
                        )}

                        <Field>
                            <Label>Email</Label>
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
                            <Label>Password</Label>
                            <Input
                                type="password"
                                name="password"
                                required
                                autoComplete="current-password"
                                invalid={!!errors.password}
                            />
                            {errors.password && <ErrorMessage>{errors.password}</ErrorMessage>}
                        </Field>

                        <CheckboxField>
                            <Checkbox name="remember" value="true" />
                            <Label>Remember me</Label>
                        </CheckboxField>

                        <Button type="submit" className="w-full" disabled={processing}>
                            {processing ? 'Signing in…' : 'Sign in'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
