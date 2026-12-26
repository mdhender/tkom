import { router, usePage } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, User } from '@/types';

type Role = 'member' | 'administrator';

function changeRole(user: User, role: Role) {
    router.patch(`/admin/users/${user.id}/role`, { role }, { preserveScroll: true });
}

export default function Index({ users }: { users: User[] }) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Users">
            <Table>
                <TableHead>
                    <TableRow>
                        <TableHeader>Name</TableHeader>
                        <TableHeader>Email</TableHeader>
                        <TableHeader>Role</TableHeader>
                        <TableHeader className="text-right">Actions</TableHeader>
                    </TableRow>
                </TableHead>
                <TableBody>
                    {users.map((user) => (
                        <TableRow key={user.id}>
                            <TableCell className="font-medium">{user.name}</TableCell>
                            <TableCell className="text-zinc-500 dark:text-zinc-400">{user.email}</TableCell>
                            <TableCell>
                                {user.id === auth.user?.id ? (
                                    <Badge color="amber">Administrator (you)</Badge>
                                ) : (
                                    <Select
                                        aria-label={`Role for ${user.name}`}
                                        className="max-w-44"
                                        value={user.is_admin ? 'administrator' : 'member'}
                                        onChange={(e) => changeRole(user, e.target.value as Role)}
                                    >
                                        <option value="member">Member</option>
                                        <option value="administrator">Administrator</option>
                                    </Select>
                                )}
                            </TableCell>
                            <TableCell>
                                <div className="flex justify-end">
                                    {!user.is_admin && (
                                        <Button
                                            outline
                                            onClick={() => router.post(`/admin/users/${user.id}/impersonation`)}
                                        >
                                            Impersonate
                                        </Button>
                                    )}
                                </div>
                            </TableCell>
                        </TableRow>
                    ))}
                </TableBody>
            </Table>
        </AppLayout>
    );
}
