import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/react/20/solid';
import clsx from 'clsx';
import { useEffect, useState } from 'react';
import { races } from './races';

const interval = 6000;

type Props = {
    active: number;
    onChange: (index: number) => void;
};

export function RaceCarousel({ active, onChange }: Props) {
    const [paused, setPaused] = useState(false);
    const [reducedMotion, setReducedMotion] = useState(false);

    useEffect(() => {
        const query = window.matchMedia('(prefers-reduced-motion: reduce)');
        setReducedMotion(query.matches);
        const update = (e: MediaQueryListEvent) => setReducedMotion(e.matches);
        query.addEventListener('change', update);
        return () => query.removeEventListener('change', update);
    }, []);

    useEffect(() => {
        if (paused || reducedMotion) {
            return;
        }
        const timer = window.setTimeout(() => onChange((active + 1) % races.length), interval);
        return () => window.clearTimeout(timer);
    }, [active, paused, reducedMotion, onChange]);

    const go = (step: number) => onChange((active + step + races.length) % races.length);

    return (
        <div
            role="region"
            aria-roledescription="carousel"
            aria-label="The races of Medokh"
            className="group relative"
            onMouseEnter={() => setPaused(true)}
            onMouseLeave={() => setPaused(false)}
            onFocus={() => setPaused(true)}
            onBlur={() => setPaused(false)}
        >
            <div className="relative aspect-[3/2] overflow-hidden rounded-sm bg-amber-50 shadow-[6px_6px_0_0_rgb(23_37_84)] ring-4 ring-zinc-950">
                {races.map((race, index) => (
                    <figure
                        key={race.name}
                        role="group"
                        aria-roledescription="slide"
                        aria-label={`${index + 1} of ${races.length}: ${race.name}`}
                        aria-hidden={index !== active}
                        className={clsx(
                            'absolute inset-0 transition-opacity duration-700 ease-in-out motion-reduce:transition-none',
                            index === active ? 'opacity-100' : 'pointer-events-none opacity-0',
                        )}
                    >
                        <img
                            src={race.image}
                            alt={`${race.name}, drawn as a 1960s comic book panel`}
                            className="size-full object-cover"
                            decoding="async"
                        />
                        <figcaption className="absolute top-3 left-3 max-w-[75%] border-2 border-zinc-950 bg-yellow-300 px-3 py-1.5 shadow-[3px_3px_0_0_rgb(9_9_11)] sm:top-5 sm:left-5">
                            <span className="block text-sm font-black tracking-wide text-zinc-950 uppercase sm:text-base">
                                {race.name}
                            </span>
                        </figcaption>
                    </figure>
                ))}

                <button
                    type="button"
                    onClick={() => go(-1)}
                    aria-label="Previous race"
                    className="absolute top-1/2 left-3 -translate-y-1/2 rounded-full border-2 border-zinc-950 bg-white/90 p-1.5 text-zinc-950 opacity-0 transition group-hover:opacity-100 focus-visible:opacity-100 max-sm:opacity-100"
                >
                    <ChevronLeftIcon className="size-5" />
                </button>
                <button
                    type="button"
                    onClick={() => go(1)}
                    aria-label="Next race"
                    className="absolute top-1/2 right-3 -translate-y-1/2 rounded-full border-2 border-zinc-950 bg-white/90 p-1.5 text-zinc-950 opacity-0 transition group-hover:opacity-100 focus-visible:opacity-100 max-sm:opacity-100"
                >
                    <ChevronRightIcon className="size-5" />
                </button>
            </div>

            <div className="mt-6 flex justify-center gap-2">
                {races.map((race, index) => (
                    <button
                        key={race.name}
                        type="button"
                        onClick={() => onChange(index)}
                        aria-label={`Show ${race.name}`}
                        aria-current={index === active}
                        className={clsx(
                            'h-2 rounded-full transition-all',
                            index === active
                                ? 'w-8 bg-blue-900 dark:bg-blue-300'
                                : 'w-2 bg-blue-900/25 hover:bg-blue-900/50 dark:bg-blue-300/50 dark:hover:bg-blue-300/80',
                        )}
                    />
                ))}
            </div>
        </div>
    );
}
