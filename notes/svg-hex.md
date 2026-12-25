# SVG Hex Map Rendering

The SVG map uses flat-topped hexes in an odd-q layout.
The overview shows terrain colors. Zooming in adds `(x,y)` labels.

## Output

- Current: SVG
- Planned: PNG

## Terrain Colors

The map and legend share these CSS fill colors. Red is reserved for volcanic activity.

| Terrain         | Fill Colour        | Notes                |
|-----------------|--------------------|----------------------|
| plains          | `#C6D990`          | light grass green    |
| forests         | `forestgreen`      | forest green         |
| mountains       | `chocolate`        | brown                |
| hills           | `#D8B565`          | golden ochre         |
| forested hills  | `#345747`          | deep evergreen       |
| wastelands      | `#AD9590`          | dusty ash brown      |
| lakes           | `lightblue`        | light blue           |
| seas            | `deepskyblue`      | bright blue          |
| (unknown)       | `fuchsia`          | fallback             |

## Unused Terrain and State Colors

| Terrain or state | Fill Colour        | Notes                |
|------------------|--------------------|----------------------|
| desert          | `khaki`            |                      |
| delta           | `darkolivegreen`   |                      |
| gravel          | `darkgray`         |                      |
| frozen          | `white`            |                      |
| rock            | `gainsboro`        |                      |
| rough           | `lightgray`        |                      |
| sacredmountain  | `gold`             |                      |
| saltmarsh       | `yellowgreen`      |                      |
| steppe          | `linen`            |                      |
| swamp           | `mediumseagreen`   |                      |

## Future Plans

1. Use a background fill for the terrain.
   Terrain should be immutable for a hex.
2. Apply a foreground fill or icon for the current state (frozen, desert, volcanic).
