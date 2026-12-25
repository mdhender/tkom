import { router } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import AppLayout from '@/layouts/AppLayout';
import type { User } from '@/types';

export default function Index({ users }: { users: User[] }) {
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
                            <TableCell className="text-zinc-500">{user.email}</TableCell>
                            <TableCell>
                                {user.is_admin ? (
                                    <Badge color="amber">Administrator</Badge>
                                ) : (
                                    <Badge color="zinc">Member</Badge>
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
