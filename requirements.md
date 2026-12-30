Make an app that shows statistics from the game 7 Days to Die. The app runs as a CLI app and shows the data in real-time.

* The app must support Windows. It shouldn't require install and must be self-contained in that it doesn't need any apps that aren't on Windows by default
* The source of the data is the log files in %appdata%\7DaysToDie\logs
* The app loads the data for the current session, and then monitors the logs for new data as it arrives in real-time. Current session is defined as the most recent log file provided it was created within the last 12 hours. If older than 12 hours, then the app shows no data and waits for a new log file to be created and loads the data if a new file appears. This is necessary since the app may be started before the game starts.
* The app needs to not get an exclusive lock on the file since the game will continue to write to the file
* Ctrl-C exits the app
* The window ought to fill the screen. Assume a minimal terminal size of 80x24. If the window is smaller, show a "please enlarge the window" message instead of a broken layout.
* If there is no data to display, then show empty charts and tables and a message at the top noting that no data exists
* When the app is started, populate the statistics from the log files and then begin monitoring for new entries
* The screens should redraw automatically as new data arrives (every 3 seconds).

Note that by "player", I mean a human participant in the game, as opposed to zombies or animals.

Information to display (for the current session):
* Count of zombies killed by each player (as a table).
** Example log entry: "Entity zombieTomClark 5176 killed by syzygy2112 181" which indicates that the player "syzygy2112" killed a zombie.
* Count of player deaths by each player (as a table). Only include players in the list that died. Deaths are included regardless of the cause (e.g., killed by zombies, animals, fall damage,or other players).
** Example log entry: "GMSG: Player 'boilermaker12' died" which indicates that player "boilermaker12" died. Use only the "GMSG" messages so that player deaths are not counted multiple times.
* Count of animals (non-zombies) killed by each player (as a table)
** Example log entry: "Entity animalChicken 5193 killed by Luke Murphey 171" which indicates that the player "Luke Murphey" killed an animal. An animal has an entity name that starts with "animal" and doesn't include the word "zombie". For example, the entity "animalZombieDog" ought to be considered a zombie, not an animal.
* Count of active zombies, taken from the `Zom:` field of the most recent periodic status line. Show the time of that status line next to the count, because the game writes it only about every 30 seconds. If no status line exists yet, show "--".
** Example log entry: "2026-12-18T19:48:14 239.163 INF Time: 3.69m FPS: 59.79 Heap: 2436.9MB Max: 2436.9MB Chunks: 289 CGO: 225 Ply: 1 Zom: 1 Ent: 5 (5) Items: 0 CO: 1 RSS: 5139.1MB" which indicates that 1 zombie is active.
* Chart of active zombies over the entire session, with one data point per status line (about every 30 seconds).
** Set the y-axis maximum to the value of "GamePref.MaxSpawnedZombies" from the start of the log (for example, "GamePref.MaxSpawnedZombies = 64"). If that setting is missing, scale the axis to the data.
* List of warning ("WRN") or error ("ERR") messages within the last 30 seconds in a table format. This should be limited to the most recent 5 log entries.

There are log files in %appdata%\7DaysToDie\logs which can be used for testing.

The panels ought to be displayed in the following order:
1. Row 1, col 1:Count of zombies killed by each player.
2. Row 1, col 2:Count of player deaths by each player.
3. Row 1, col 3:Count of animals killed by each player.
4. Row 2, col 1: Count of active zombies with the time of the most recent status line.
5. Row 2, col 2-3: Chart of active zombies over the entire session.
6. Row 3, col 1-3: List of warning or error messages within the last 30 seconds.