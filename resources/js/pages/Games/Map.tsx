import { useLayoutEffect, useRef, useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Heading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game } from '@/types';

const colors: Record<string, string> = {
    plains: 'wheat',
    forests: 'forestgreen',
    mountains: 'chocolate',
    hills: 'linen',
    'forested hills': 'darkolivegreen',
    wastelands: 'indianred',
    lakes: 'lightblue',
    seas: 'deepskyblue',
};

type Props = {
    game: Game;
    width: number;
    height: number;
    hexes: { x: number; y: number; terrain: string }[];
};

const radius = 36;
const row = Math.sqrt(3) * radius;
const half = radius / 2;
const points = `${-radius},0 ${-half},${-row / 2} ${half},${-row / 2} ${radius},0 ${half},${row / 2} ${-half},${row / 2}`;

export default function GameMap({ game, width, height, hexes }: Props) {
    const [focus, setFocus] = useState<{ x: number; y: number } | null>(null);
    const viewport = useRef<HTMLDivElement>(null);
    const mapWidth = (1.5 * width + 0.5) * radius;
    const mapHeight = (height + 0.5) * row;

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
        >
            {hexes.map(({ x, y, terrain }) => (
                <g
                    key={`${x},${y}`}
                    transform={`translate(${radius * (1 + 1.5 * x)},${row * (height - y - 0.5 + (x % 2) / 2)})`}
                >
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
