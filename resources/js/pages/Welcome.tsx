import { Head, usePage } from '@inertiajs/react';
import clsx from 'clsx';
import { useState } from 'react';
import { Button } from '@/components/catalyst/button';
import type { SharedProps } from '@/types';
import { RaceCarousel } from '@/welcome/RaceCarousel';
import { races } from '@/welcome/races';

export default function Welcome() {
    const { auth } = usePage<SharedProps>().props;
    const [active, setActive] = useState(0);

    return (
        <div className="min-h-dvh bg-white text-zinc-950 dark:bg-zinc-900 dark:text-zinc-200">
            <Head title="The Keys of Medokh" />

            <header className="mx-auto flex max-w-7xl items-center justify-between p-6 lg:px-8">
                <span className="font-serif text-xl text-blue-900 italic dark:text-blue-300">The Keys of Medokh</span>
                <div className="flex items-center gap-4">
                    <a
                        href="/rulebook.html"
                        className="text-sm font-medium text-zinc-600 transition-colors hover:text-blue-900 dark:text-zinc-300 dark:hover:text-blue-300"
                    >
                        Rulebook
                    </a>
                    {auth.user ? <Button href="/dashboard">Dashboard</Button> : <Button href="/login">Sign in</Button>}
                </div>
            </header>

            <main>
                <section className="mx-auto max-w-4xl px-6 pt-16 pb-20 text-center sm:pt-24 lg:px-8">
                    <p className="font-serif text-xl/8 text-pretty text-zinc-600 italic sm:text-2xl/9 dark:text-zinc-300">
                        Rampage Games and Temple Games proudly present a new PBM game of High Adventure, exploration and
                        warfare; of awesome creatures and potent magiks; of warring races guided by the Gods in pursuit
                        of Their aims…
                    </p>
                    <h1 className="mt-10 font-serif text-6xl tracking-tight text-blue-900 uppercase italic sm:text-8xl dark:text-blue-300">
                        The Keys of Medokh
                    </h1>
                </section>

                <section className="mx-auto max-w-2xl px-6 lg:px-8">
                    <p className="text-lg/8 text-zinc-700 first-letter:float-left first-letter:mr-3 first-letter:font-serif first-letter:text-7xl/[0.9] first-letter:text-blue-900 dark:text-zinc-200 dark:first-letter:text-blue-300">
                        <em className="font-semibold">Imagine</em> a world of epic proportions; of towering mountain
                        ranges and vast forestlands; of barren wastelands and sleepy valleys. Imagine a world of
                        breathtaking beauty; of sky-blue lakes and green pastures, and of golden plains as far as the
                        eye can see and farther. And imagine a world where behind this peaceful scene lurks a festering
                        evil intent upon its destruction and eternal damnation.
                    </p>
                </section>

                <section className="mx-auto max-w-7xl px-6 py-20 sm:py-24 lg:px-8">
                    <p className="mx-auto max-w-2xl text-lg/8 text-zinc-700 dark:text-zinc-200">
                        Imagine the people of such a glorious land, and in a time and place far removed from our own
                        drab existence:
                    </p>
                    <div className="mx-auto mt-12 max-w-4xl">
                        <RaceCarousel active={active} onChange={setActive} />
                    </div>
                    <ul className="mx-auto mt-16 grid max-w-2xl grid-cols-1 gap-4 text-base/7 text-zinc-600 sm:grid-cols-2 lg:max-w-none lg:grid-cols-3 lg:gap-x-8 dark:text-zinc-300">
                        {races.map((race, index) => (
                            <li key={race.name}>
                                <button
                                    type="button"
                                    onClick={() => setActive(index)}
                                    aria-pressed={index === active}
                                    className={clsx(
                                        'flex size-full flex-col justify-start border-l-2 py-2 pr-3 pl-5 text-left transition-colors',
                                        index === active
                                            ? 'border-blue-900 bg-blue-900/5 dark:border-blue-300 dark:bg-blue-300/10'
                                            : 'border-blue-900/20 hover:border-blue-900/50 dark:border-blue-300/25 dark:hover:border-blue-300/60',
                                    )}
                                >
                                    <span className="block font-serif text-2xl text-blue-900 italic dark:text-blue-300">
                                        {race.name}
                                    </span>
                                    <span className="mt-1 block">{race.description}</span>
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>

                <section className="mx-auto max-w-2xl px-6 pb-24 text-center lg:px-8">
                    <p className="text-lg/8 text-zinc-700 dark:text-zinc-200">
                        Imagine a world of <em>pure fantasy</em> in the true, unblemished sense of the word.
                    </p>
                    <p className="mt-10 font-serif text-3xl text-blue-900 italic dark:text-blue-300">
                        Imagine Medokh’s World.
                    </p>
                </section>
            </main>
        </div>
    );
}
