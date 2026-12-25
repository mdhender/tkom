# Fog of war

The world records what is true. Each player position remembers the latest facts it learned, even when the world has since changed. The game does not keep a history of player maps or reconstruct a view for a past turn.

**Administrators always see the true world record, even when they hold a player position in the game.** An administrator's access never grants other players knowledge.

## Which map the server returns

`actions.MapHexes` chooses the data source for the authenticated account and requested game, in this order:

| Viewer | Source | Last seen turn |
| --- | --- | --- |
| Administrator, regardless of other roles | All current `hexes` in the game | Omitted |
| Assigned game master | All current `hexes` in that game | Omitted |
| Player | Only that position's `player_hexes`, with coordinates from `hexes` | Observation turn for each hex |
| Anyone else | No access | None |

When adding a map endpoint, use the signed-in user and authorize access to the game. Never accept a position ID from the browser to select a player's knowledge. Send only the resulting map fields. Sending the actual world and hiding unknown hexes in React would disclose them in the response.

## What a position remembers today

`models.PlayerHex` stores one row per `(game_player_id, hex_id)`. It copies terrain and the frozen, desert and volcanic flags, along with `last_seen_turn`. Missing rows mean unexplored hexes. A new position starts empty and can accumulate at most 10,000 terrain records per game. Knowledge stays with the position when it becomes inactive. Deleting the position or hex removes its observations.

Trusted game code calls `actions.ObserveHexes(ctx, playerID, turn, hexes...)` with the **game position ID**, a nonnegative observation turn and the snapshots captured at that time. The caller decides what the position can learn. Never bind snapshots from player input or reconstruct a delayed report by reading today's terrain.

- Each hex ID must be unique within the report and belong to the position's game. Every snapshot must specify a recognized terrain. If any check fails, the entire report is rejected. The game stores Badlands as `wastelands`.
- Each snapshot replaces all terrain fields, including flags that changed to false. Omitted hexes keep their prior knowledge. Reading the map never refreshes it.
- An older observation cannot replace a newer one. For the same turn, the last applied snapshot wins. If phases can arrive out of order, add an observation phase or sequence number before relying on that ordering.

## Future observations must distinguish absence from ignorance

Terrain observations say nothing about occupants. When tribes, armies, settlements or resources enter the game, keep knowledge and observation times separate for categories that a player can discover independently. A complete survey can establish that a category is empty. A partial sighting can establish presence without clearing anything else.

For example, consider a scout reporting on (5,5):

| Turn | Event | What the player should see |
| --- | --- | --- |
| 2 | Scout identifies plains but cannot survey occupants. | Plains; occupants unknown. |
| 3 | Scout sees orc tribes. | Plains with orc tribes. |
| 4 | Orcs leave unseen. | Orc tribes, last seen on turn 3. |
| 5 | A complete survey finds no occupants. | Plains, known empty as of turn 5. |
| 6 | A delayed copy of the turn 3 report arrives. | Still empty as of turn 5. |

Record the turn of a complete survey even when it finds nothing. Otherwise an empty list cannot distinguish an unexplored category from a confirmed absence, and an old report could bring back the orcs.

## Visibility and presentation come later

The current actions neither calculate sight nor run automatically during turn processing. Future visibility rules should determine which hexes and facts a position can observe, then submit those observations. Keep the set of currently visible hexes separate from remembered knowledge: a unit can enter and leave a hex in the same turn.

The map can then leave unexplored hexes blank, mute explored hexes outside current sight and show visible hexes in full color. Show the observation turn or age of remembered information. Do not expire it merely because time has passed.
