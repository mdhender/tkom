import {
    ArrowRightStartOnRectangleIcon,
    BookOpenIcon,
    ChevronUpIcon,
    ComputerDesktopIcon,
    EnvelopeIcon,
    GlobeAltIcon,
    HomeIcon,
    MoonIcon,
    SunIcon,
    UsersIcon,
} from '@heroicons/react/16/solid';
import { router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import { Avatar } from '@/components/catalyst/avatar';
import { Button } from '@/components/catalyst/button';
import {
    Dropdown,
    DropdownButton,
    DropdownDivider,
    DropdownHeader,
    DropdownItem,
    DropdownLabel,
    DropdownMenu,
} from '@/components/catalyst/dropdown';
import { Heading } from '@/components/catalyst/heading';
import { Navbar, NavbarItem, NavbarSection, NavbarSpacer } from '@/components/catalyst/navbar';
import {
    Sidebar,
    SidebarBody,
    SidebarFooter,
    SidebarHeader,
    SidebarHeading,
    SidebarItem,
    SidebarLabel,
    SidebarSection,
    SidebarSpacer,
} from '@/components/catalyst/sidebar';
import { SidebarLayout } from '@/components/catalyst/sidebar-layout';
import type { SharedProps, User } from '@/types';

type AppLayoutProps = {
    title?: string;
    children: ReactNode;
};

function initials(name: string): string {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) {
        return '?';
    }
    if (parts.length === 1) {
        return parts[0].slice(0, 2).toUpperCase();
    }
    return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

function AccountMenu({
    user,
    impersonating,
    anchor,
}: {
    user: User;
    impersonating: boolean;
    anchor: 'top start' | 'bottom end';
}) {
    return (
        <DropdownMenu className="min-w-64" anchor={anchor}>
            <DropdownHeader>
                <div className="pr-6">
                    <div className="text-xs text-zinc-500 dark:text-zinc-400">
                        {impersonating ? 'Impersonating' : 'Signed in as'}
                    </div>
                    <div className="truncate text-sm/6 font-medium text-zinc-900 dark:text-white">{user.email}</div>
                </div>
            </DropdownHeader>
            <DropdownDivider />
            <DropdownItem onClick={() => router.post('/logout')}>
                <ArrowRightStartOnRectangleIcon />
                <DropdownLabel>{impersonating ? 'Stop impersonating' : 'Log out'}</DropdownLabel>
            </DropdownItem>
        </DropdownMenu>
    );
}

const themes = {
    light: { icon: SunIcon, next: 'dark' },
    dark: { icon: MoonIcon, next: 'system' },
    system: { icon: ComputerDesktopIcon, next: 'light' },
} as const;

export default function AppLayout({ title, children }: AppLayoutProps) {
    const page = usePage<SharedProps>();
    const { name, auth } = page.props;
    const toast = page.flash?.toast;
    const pathname = page.url.split('?')[0];
    const user = auth.user;
    const [theme, setTheme] = useState<keyof typeof themes>('system');
    useEffect(() => {
        const saved = document.documentElement.dataset.theme;
        if (saved === 'light' || saved === 'dark') setTheme(saved);
    }, []);

    const { icon: ThemeIcon, next } = themes[theme];
    const label = `Theme: ${theme}. Switch to ${next === 'system' ? 'system default' : next}`;
    function switchTheme() {
        setTheme(next);
        if (next === 'system') delete document.documentElement.dataset.theme;
        else document.documentElement.dataset.theme = next;
        try {
            if (next === 'system') localStorage.removeItem('theme');
            else localStorage.setItem('theme', next);
        } catch {
            // The switch still works for this page when storage is blocked.
        }
    }
    const themeSwitch = (
        <NavbarItem onClick={switchTheme} aria-label={label} title={label}>
            <ThemeIcon />
        </NavbarItem>
    );

    return (
        <SidebarLayout
            navbar={
                <Navbar>
                    <NavbarSpacer />
                    {themeSwitch}
                    {user && (
                        <NavbarSection>
                            <Dropdown>
                                <DropdownButton as={NavbarItem} aria-label="Account menu">
                                    <Avatar initials={initials(user.name)} square className="bg-zinc-900 text-white" />
                                </DropdownButton>
                                <AccountMenu user={user} impersonating={auth.impersonating} anchor="bottom end" />
                            </Dropdown>
                        </NavbarSection>
                    )}
                </Navbar>
            }
            sidebar={
                <Sidebar>
                    <SidebarHeader>
                        <div className="flex items-center gap-2">
                            <SidebarItem href="/dashboard" className="min-w-0 flex-1">
                                <SidebarLabel>{name}</SidebarLabel>
                            </SidebarItem>
                            <div className="max-lg:hidden">{themeSwitch}</div>
                        </div>
                    </SidebarHeader>

                    <SidebarBody>
                        <SidebarSection>
                            <SidebarItem href="/dashboard" current={pathname === '/dashboard'}>
                                <HomeIcon />
                                <SidebarLabel>Dashboard</SidebarLabel>
                            </SidebarItem>
                            <SidebarItem
                                href="/games"
                                current={pathname === '/games' || pathname.startsWith('/games/')}
                            >
                                <GlobeAltIcon />
                                <SidebarLabel>Games</SidebarLabel>
                            </SidebarItem>
                            <SidebarItem href="/rulebook.html" target="_blank" rel="noopener noreferrer">
                                <BookOpenIcon />
                                <SidebarLabel>Rulebook</SidebarLabel>
                            </SidebarItem>
                        </SidebarSection>

                        {auth.can.manageInvitations && (
                            <SidebarSection>
                                <SidebarHeading>Administration</SidebarHeading>
                                <SidebarItem
                                    href="/admin/invitations"
                                    current={pathname.startsWith('/admin/invitations')}
                                >
                                    <EnvelopeIcon />
                                    <SidebarLabel>Invitations</SidebarLabel>
                                </SidebarItem>
                                <SidebarItem href="/admin/users" current={pathname.startsWith('/admin/users')}>
                                    <UsersIcon />
                                    <SidebarLabel>Users</SidebarLabel>
                                </SidebarItem>
                            </SidebarSection>
                        )}

                        <SidebarSpacer />
                    </SidebarBody>

                    {user && (
                        <SidebarFooter className="max-lg:hidden">
                            <Dropdown>
                                <DropdownButton as={SidebarItem}>
                                    <span className="flex min-w-0 items-center gap-3">
                                        <Avatar
                                            initials={initials(user.name)}
                                            square
                                            className="size-10 bg-zinc-900 text-white"
                                        />
                                        <span className="min-w-0">
                                            <span className="block truncate text-sm/5 font-medium text-zinc-950 dark:text-white">
                                                {user.name}
                                            </span>
                                            <span className="block truncate text-xs/5 font-normal text-zinc-600 dark:text-zinc-400">
                                                {user.is_admin ? 'Administrator' : 'Member'}
                                            </span>
                                        </span>
                                    </span>
                                    <ChevronUpIcon />
                                </DropdownButton>
                                <AccountMenu user={user} impersonating={auth.impersonating} anchor="top start" />
                            </Dropdown>
                        </SidebarFooter>
                    )}
                </Sidebar>
            }
        >
            {auth.impersonating && user && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
                    <span>
                        You are impersonating <span className="font-semibold">{user.name}</span> ({user.email}).
                    </span>
                    <Button outline onClick={() => router.delete('/impersonation')}>
                        Stop impersonating
                    </Button>
                </div>
            )}

            {typeof toast === 'string' && toast.length > 0 && (
                <div className="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-200">
                    {toast}
                </div>
            )}

            {title && <Heading className="mb-6">{title}</Heading>}

            {children}
        </SidebarLayout>
    );
}
