import dwarves from '../../images/races/dwarves.webp';
import halflings from '../../images/races/halflings.webp';
import highElves from '../../images/races/high-elves.webp';
import humans from '../../images/races/humans.webp';
import kobolds from '../../images/races/kobolds.webp';
import orcs from '../../images/races/orcs.webp';

export type Race = {
    name: string;
    description: string;
    image: string;
};

export const races: Race[] = [
    { name: 'High Elves', description: 'The noble High Elves of the deep forestlands.', image: highElves },
    {
        name: 'Dwarves',
        description: 'The stout, powerful Dwarven clans in their great mountain ranges.',
        image: dwarves,
    },
    { name: 'Orcs', description: 'The cruel and barbaric Orcs of the crags and peaks.', image: orcs },
    {
        name: 'Humans',
        description: 'The proud and warlike Human Horseclans of the wide open plains and golden savannahs.',
        image: humans,
    },
    {
        name: 'Halflings',
        description: 'The crafty Halflings in the peaceful valleys of their forested hills.',
        image: halflings,
    },
    { name: 'Kobolds', description: 'The vermin-like Kobolds of the dark fens and barren wastelands.', image: kobolds },
];
