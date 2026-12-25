import { useLayoutEffect, useRef, useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Switch, SwitchField } from '@/components/catalyst/switch';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

const colors: Record<string, string> = {
    plains: '#C6D990',
    forests: 'forestgreen',
    mountains: 'chocolate',
    hills: '#D8B565',
    'forested hills': '#345747',
    wastelands: '#AD9590',
    lakes: 'lightblue',
    seas: 'deepskyblue',
};

type Props = {
    game: Game;
    width: number;
    height: number;
    hexes: { x: number; y: number; terrain: string }[];
    tribes: Tribe[];
};

type Tribe = { id: number; name: string; race: string; player: string; x: number; y: number };

const radius = 36;
const row = Math.sqrt(3) * radius;
const half = radius / 2;
const points = `${-radius},0 ${-half},${-row / 2} ${half},${-row / 2} ${radius},0 ${half},${row / 2} ${-half},${row / 2}`;

export default function GameMap({ game, width, height, hexes, tribes }: Props) {
    const [focus, setFocus] = useState<{ x: number; y: number } | null>(null);
    const [showTribes, setShowTribes] = useState(false);
    const [selected, setSelected] = useState<Set<number>>(new Set());
    const viewport = useRef<HTMLDivElement>(null);
    const mapWidth = (1.5 * width + 0.5) * radius;
    const mapHeight = (height + 0.5) * row;
    const center = (x: number, y: number) => ({
        x: radius * (1 + 1.5 * x),
        y: row * (height - y - 0.5 + (x % 2) / 2),
    });

    const toggleTribe = (tribe: Tribe) => {
        const next = new Set(selected);
        if (next.delete(tribe.id)) {
            setSelected(next);
            return;
        }
        setSelected(next.add(tribe.id));
        setFocus(center(tribe.x, tribe.y));
    };

    useLayoutEffect(() => {
        const area = viewport.current;
        if (area && focus) {
            area.scrollLeft = focus.x - area.clientWidth / 2;
            area.scrollTop = focus.y - area.clientHeight / 2;
            area.focus({ preventScroll: true });
        }
    }, [focus]);

    const map = (
        <svg
            role="img"
            aria-label={`${game.name} terrain, ${width} by ${height} hexes, north up`}
            viewBox={`0 0 ${mapWidth} ${mapHeight}`}
            width={mapWidth}
            height={mapHeight}
            className={focus ? 'max-w-none' : 'h-auto max-h-[65svh] w-auto max-w-full'}
            textAnchor="middle"
            fontSize="12"
            fontWeight="600"
            onClick={(event) => {
                const marker = (event.target as Element).closest('[data-tribe]');
                const tribe = marker && tribes.find((t) => String(t.id) === marker.getAttribute('data-tribe'));
                if (tribe) {
                    event.stopPropagation();
                    toggleTribe(tribe);
                }
            }}
        >
            {hexes.map(({ x, y, terrain }) => (
                <g key={`${x},${y}`} transform={`translate(${center(x, y).x},${center(x, y).y})`}>
                    <title>{`(${x},${y}) ${terrain}`}</title>
                    <polygon
                        points={points}
                        fill={colors[terrain] ?? 'fuchsia'}
                        stroke="#27272a"
                        strokeOpacity="0.28"
                        strokeWidth={focus ? 1 : 3}
                    />
                    {focus && (
                        <text y="4" fill={terrain === 'forests' || terrain === 'forested hills' ? 'white' : 'black'}>
                            {`(${x},${y})`}
                        </text>
                    )}
                </g>
            ))}
            {showTribes &&
                tribes.map((tribe) => {
                    const { x, y } = center(tribe.x, tribe.y);
                    return (
                        <g
                            key={tribe.id}
                            data-tribe={tribe.id}
                            transform={`translate(${x},${y})`}
                            className="cursor-pointer"
                        >
                            <title>{`${tribe.name} (${tribe.player}) at (${tribe.x},${tribe.y})`}</title>
                            {focus ? (
                                <polygon points={points} fill="transparent" />
                            ) : (
                                <circle r={radius * 2} fill="transparent" />
                            )}
                            {selected.has(tribe.id) && (
                                <g fill="none" pointerEvents="none" strokeLinejoin="round">
                                    {focus ? (
                                        <>
                                            <polygon points={points} stroke="#18181b" strokeWidth="10" />
                                            <polygon points={points} stroke="#fde047" strokeWidth="6" />
                                        </>
                                    ) : (
                                        <>
                                            <circle r={radius * 3.2} stroke="#18181b" strokeWidth="30" />
                                            <circle r={radius * 3.2} stroke="#fde047" strokeWidth="20" />
                                        </>
                                    )}
                                </g>
                            )}
                            <circle
                                cy={focus ? -16 : 0}
                                r={focus ? 8 : 32}
                                fill="#dc2626"
                                stroke="white"
                                strokeWidth={focus ? 2.5 : 8}
                            />
                        </g>
                    );
                })}
        </svg>
    );

    return (
        <AppLayout>
            <div className="flex flex-wrap items-center justify-between gap-3">
                <Heading>{game.name} map</Heading>
                <div className="flex gap-2">
                    <Button outline href={`/games/${game.id}`}>
                        Back to game
                    </Button>
                    {focus && <Button onClick={() => setFocus(null)}>Full map</Button>}
                </div>
            </div>
            <Text className="mt-2">
                {focus ? 'Scroll to explore the map.' : 'Select a location to zoom in and see coordinates.'}
            </Text>
            <ul className="my-4 flex flex-wrap gap-x-4 gap-y-2 text-sm text-zinc-700 dark:text-zinc-300">
                {Object.entries(colors).map(([terrain, color]) => (
                    <li key={terrain} className="flex items-center gap-1.5">
                        <span className="size-3.5 rounded-sm ring-1 ring-black/15" style={{ backgroundColor: color }} />
                        {terrain[0].toUpperCase() + terrain.slice(1)}
                    </li>
                ))}
            </ul>
            <SwitchField className="mb-4 max-w-xs">
                <Label>Show player tribes</Label>
                <Switch checked={showTribes} onChange={setShowTribes} />
            </SwitchField>
            {showTribes && (
                <section className="mb-4">
                    <Subheading level={3}>Player tribes</Subheading>
                    {tribes.length ? (
                        <>
                            <Text className="mt-1">
                                Select a tribe here or its marker on the map to highlight it and zoom to its hex.
                            </Text>
                            <ul className="mt-2 flex flex-wrap gap-2">
                                {tribes.map((tribe) => (
                                    <li key={tribe.id}>
                                        <button
                                            type="button"
                                            aria-pressed={selected.has(tribe.id)}
                                            onClick={() => toggleTribe(tribe)}
                                            className="rounded-lg px-3 py-1.5 text-left text-sm ring-1 ring-zinc-950/10 hover:bg-zinc-950/5 aria-pressed:bg-yellow-100 aria-pressed:ring-2 aria-pressed:ring-yellow-500 dark:ring-white/15 dark:hover:bg-white/5 dark:aria-pressed:bg-yellow-400/15"
                                        >
                                            <span className="block font-medium text-zinc-950 dark:text-white">
                                                {tribe.name}
                                            </span>
                                            <span className="block text-zinc-500 dark:text-zinc-400">
                                                {tribe.player} · ({tribe.x},{tribe.y})
                                            </span>
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        </>
                    ) : (
                        <Text className="mt-1">No players have chosen a tribe yet.</Text>
                    )}
                </section>
            )}
            {focus ? (
                <div
                    ref={viewport}
                    tabIndex={0}
                    aria-label="Hex coordinates"
                    role="region"
                    className="h-[65svh] overflow-auto rounded-lg"
                >
                    {map}
                </div>
            ) : (
                <button
                    type="button"
                    className="mx-auto block max-w-full cursor-zoom-in"
                    aria-label="Zoom in on the map"
                    onClick={(event) => {
                        const bounds = event.currentTarget.getBoundingClientRect();
                        setFocus({
                            x: event.detail ? ((event.clientX - bounds.left) / bounds.width) * mapWidth : mapWidth / 2,
                            y: event.detail
                                ? ((event.clientY - bounds.top) / bounds.height) * mapHeight
                                : mapHeight / 2,
                        });
                    }}
                >
                    {map}
                </button>
            )}
        </AppLayout>
    );
}
