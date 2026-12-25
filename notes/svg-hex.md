# SVG Hex Map Rendering

Render hexes as an SVG hex map.
Each hex displays its `(x,y)` label and is colored by terrain type.
The map uses flat-topped hexes with odd-q layout.

## Output

- Planned implementations: SVG, PNG

## Terrain Colors

Uses CSS named colors inspired by this terrain palette.
Some of these need to be defined and some aren't used.

| Terrain         | Fill Colour        | Notes                |
|-----------------|--------------------|----------------------|
| plains          | `wheat`            | light tan            |
| forests         | `forestgreen`      | forest green         |
| mountains       | `chocolate`        | brown                |
| hills           | `linen`            |                      |
| wastelands      | ?                  |                      |
| forested hills  | ?                  |                      |
| desert          | `khaki`            |                      |
| lakes           | `lightblue`        | light blue           |
| seas            | `deepskyblue`      | bright blue          |
| delta           | `darkolivegreen`   |                      |
| gravel          | `darkgray`         |                      |
| frozen          | `white`            |                      |
| rock            | `gainsboro`        |                      |
| rough           | `lightgray`        |                      |
| sacredmountain  | `gold`             |                      |
| saltmarsh       | `yellowgreen`      |                      |
| steppe          | `linen`            |                      |
| swamp           | `mediumseagreen`   |                      |
| (unknown)       | `fuchsia`          | fallback — stand out |

## Future Plans

1. Use a background fill for the terrain.
   Terrain should be immutable for a hex.
2. Apply a foreground fill or icon for the current state (frozen, desert, volcanic).