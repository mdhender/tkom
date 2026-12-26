import { Form } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { ErrorMessage, Field } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import { noAutofill } from './noAutofill';

type Site = { id: number; x: number; y: number; distance: number };
export type Assets = {
    government: 'Monarchy' | 'Republican' | 'Despot';
    sites: Site[];
    settlements: {
        level: number;
        name: string;
        title: string;
        holdings: string;
        castle: boolean;
        site: Site | null;
        armies: { number: number; soldiers: number }[];
    }[];
};

export function StartingPosition({ gameId, assets }: { gameId: number; assets: Assets }) {
    const { settlements, sites, government } = assets;
    return (
        <section className="mt-6">
            <Subheading>Starting settlements and armies</Subheading>
            {sites.length > 0 && <Text>Choose both towns within 3 hexes of your city. Placement is permanent.</Text>}
            <Form action={`/games/${gameId}/towns`} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <>
                        <div className="mt-4 grid gap-3 md:grid-cols-3">
                            {settlements.map(({ level, name, title, holdings, castle, site, armies }, index) => {
                                const field = index === 0 ? 'first' : 'second';
                                return (
                                    <div
                                        key={level}
                                        className="rounded-xl border border-zinc-950/10 p-4 dark:border-white/10"
                                    >
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Subheading>
                                                {name}
                                                {castle && ' and castle'}
                                            </Subheading>
                                            <Badge>Level {level}</Badge>
                                        </div>
                                        <Text className="mt-1">
                                            {title} · {holdings} holdings
                                        </Text>
                                        <div className="my-3">
                                            {site ? (
                                                <Badge color="sky">
                                                    Hex ({site.x}, {site.y})
                                                </Badge>
                                            ) : (
                                                <Field>
                                                    <Select
                                                        {...noAutofill}
                                                        name={field}
                                                        aria-label={`${name} hex`}
                                                        defaultValue=""
                                                        required
                                                        disabled={processing}
                                                        invalid={!!errors[field]}
                                                    >
                                                        <option value="" disabled>
                                                            Choose a hex
                                                        </option>
                                                        {sites.map((s) => (
                                                            <option key={s.id} value={s.id}>
                                                                ({s.x}, {s.y}) ·{' '}
                                                                {s.distance === 0
                                                                    ? 'City'
                                                                    : `${s.distance} ${s.distance === 1 ? 'hex' : 'hexes'} away`}
                                                            </option>
                                                        ))}
                                                    </Select>
                                                    {errors[field] && <ErrorMessage>{errors[field]}</ErrorMessage>}
                                                </Field>
                                            )}
                                        </div>
                                        {armies.map((army) => (
                                            <Text key={army.number}>
                                                Army {army.number} · {army.soldiers} soldiers
                                            </Text>
                                        ))}
                                    </div>
                                );
                            })}
                        </div>
                        {sites.length > 0 && (
                            <Button className="mt-4" type="submit" disabled={processing}>
                                Place both towns
                            </Button>
                        )}
                    </>
                )}
            </Form>
            <Subheading className="mt-8">Government: {government}</Subheading>
            {government === 'Monarchy' ? (
                <>
                    <Text>You can change government once, on any turn. Your choice is permanent.</Text>
                    <Form
                        action={`/games/${gameId}/government`}
                        method="patch"
                        options={{ preserveScroll: true }}
                        className="mt-3 flex flex-wrap items-start gap-3"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field className="min-w-56">
                                    <Select
                                        {...noAutofill}
                                        name="government"
                                        aria-label="New government"
                                        required
                                        defaultValue=""
                                        disabled={processing}
                                        invalid={!!errors.government}
                                    >
                                        <option value="" disabled>
                                            Choose a government
                                        </option>
                                        <option>Republican</option>
                                        <option>Despot</option>
                                    </Select>
                                    {errors.government && <ErrorMessage>{errors.government}</ErrorMessage>}
                                </Field>
                                <Button type="submit" outline disabled={processing}>
                                    Change government
                                </Button>
                            </>
                        )}
                    </Form>
                </>
            ) : (
                <Text>You’ve used your one government change.</Text>
            )}
        </section>
    );
}
