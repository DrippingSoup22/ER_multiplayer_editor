# ER Multiplayer Editor

ER Multiplayer Editor is a free desktop save editor for **Elden Ring on PS4**.
It edits the regulation embedded in a decrypted `memory.dat`: the network
parameters behind invasions, summon signs and Blue Cipher Ring hunts; the
multiplayer compass; a rune reward for Colosseum wins; and the items each
multiplayer role earns. Earlier releases were called ER PvP Mod.

The application is available for **Windows and Linux**.

**[Download the latest release →](../../releases/latest)**

## Read this first

- **Always keep an untouched backup.** Never experiment on your only save.
- The input must already be decrypted. PlayStation's outer save encryption and
  signing are separate from this editor; use your usual save tool before and
  after editing.
- Only PS4 `memory.dat` files are supported. PC saves are refused on purpose:
  the PC game downloads vanilla network parameters at every login.
- Edits are written to a new file only when you select **Save as...**. The
  input file is never overwritten.
- Reward items are limited to goods and arrows and bolts the game itself
  gives, in counts the game allows. Give Shadow of the Erdtree items only on an account that owns the DLC.
- Multiplayer behaviour is partly decided by the server and only partly
  understood by the community. No modified save can be guaranteed risk-free
  online.

### Important: applying changes while playing online

When Elden Ring connects online on PlayStation, the server restores these
parameters the first time a character is loaded. To make the edited values
take effect:

1. Start Elden Ring and load the character.
2. Exit that character back to the title menu **without closing the game**.
3. Load the character again in the same game session.

The edited values are used after the second load. Do not close Elden Ring
between steps 2 and 3. Follow these steps for every page: all the editor's
changes live in the same embedded regulation.

## Quick start

1. Download the ZIP for your system from the latest release, extract it and
   run `ERMultiplayerEditor`.
2. Back up and decrypt your PS4 save with your usual save tool.
3. Select **Open...** and choose the decrypted `memory.dat`.
4. Pick a page in the sidebar on the left (Gameplay, Network or Rewards) and
   make your changes. A dot marks a page with unsaved changes, a red one a page
   with a value that cannot be saved; the footer says which. The file bar along
   the top (the file's name, Open...) and the footer (Discard, Save as...)
   stay visible on every page. On Gameplay and Network, the panel on the right
   explains whatever you select. The window starts in full screen: press Esc to close the editor, which asks
   first.
5. **Settings** holds the theme (Spirit, Light, Elden Ring, Parchment,
   Leather), the font (Lora or Cinzel), the full screen switch, and **Reset to
   vanilla**, which stages the game's shipped values on every page you can
   write (you still save them like any other change).
6. Select **Save as...**, check the summary of what will change, and choose a
   new destination.
7. Prepare the output for your console with the same save tool, and follow the
   two-load procedure above if you play online.

On Linux, file dialogs need `zenity`, `matedialog` or `qarma`; install one with
your distribution's package manager if Open or Save does not open.

Before a file is written, the editor checks every value and the rules between
them, rebuilds the embedded regulation, writes it beside the output, reopens it
and checks that every value reads back. Only what you changed is written: a
value the file already held, even one set by another tool, is kept as it is.
The one exception is listed in the summary: a file saved by an earlier version
of this editor gets its Twig removed from the Colosseum duel (see Gameplay).
A failed check produces an error instead of a damaged save.

## Features

### Network

One table per role, each with three presets; **All roles** sets every table
at once. On a large screen the four tables sit in a two-by-two grid, in a
smaller window they are stacked in one scrolling column. Selecting a field
shows its explanation in the panel on the right: **In short** (what raising or
lowering it does), any caution, then **In full**:

- **Invader**: candidate-list size, request cadence, timeout and search area.
- **Find Signs**: the host's sign pool and refresh timing.
- **Place Sign**: how often a placed sign is kept alive and uploaded.
- **Hunter**: Blue Cipher Ring polling, candidate capacity, timing and
  all-area search rates.

| Preset | Intent |
|---|---|
| **Vanilla** | the values shipped with the game |
| **Fast** | a noticeable improvement at a moderate request rate |
| **Aggressive** | the fastest values the editor recommends, within its safe ranges |

The editor shows 18 parameters; the panel also gives each one's vanilla
value and range. Ranges stay within the limits of the game's own parameter
definitions, except that a shipped value is always allowed and a value the
file already holds is kept. Three more
parameters are never changed by the view or the presets: Settings' **Reset to
vanilla** brings them back to the shipped values, which repairs a save edited
by an older version. Change one group at a time: some combinations can stop a
multiplayer session from forming.

### Gameplay

- **Compass**: three sliders, 0-100 m in steps of 5, for how close another
  player may come before your HUD compass stops marking them; 0 marks them at
  any distance.
  - **Invader compass**: the host, on an invader's compass (vanilla 30 m).
  - **Cooperator compass**: the host, on a cooperator's or hunter's compass
    (vanilla 0).
  - **Host compass**: cooperators and hunters, on the host's compass (vanilla 0).

  The game never marks invaders for the host's side; no setting adds that.
- **Enable Colosseum reward**: every Colosseum win pays 50,000 runes, with a
  short glow. A loss or a draw pays nothing.
- **Disable auto-equipping Phantom fingers**: the Phantom fingers and the
  Phantom Great Rune the game hands an invader stay in the inventory instead
  of taking a quick slot.
- **Prevent rune loss after dying as an invader**: invaders and Duelists keep
  their runes when they die, as with a Sacrificial Twig, and no Twig is used up.
  The Colosseum duel is not affected. An earlier version of the editor gave it
  the Twig too: opening such a file stages its removal, and the summary lists it.

### Rewards

The items each multiplayer role receives when it wins a session: the
host's reward for killing an invader (the Host tab), the cooperator, the Duelist, the Bloody Finger
and Recusant invaders, and the hunter. A role has up to 9 rewards, all drawn on every
win; each gives at most one item, so the number of rewards is how many items a
win can give. A reward holds up to 8 entries, each an item and a count of at most 99, or
what one can carry when that is less (a file
may also hold Nothing, shown as it is); one entry is drawn by chance, and a reward's chances must add up to
100%, in steps of 0.01%. In vanilla every role gets a Rune Arc and a
Furlcalling Finger Remedy, the Duelist and the Host only the Remedy.

Pick a role: its nine reward slots are listed on the left, and the selected
reward's entries on the right. Drag an entry's bar, or type its chance in the
box: only that entry changes, and it locks. A lock means only that Equal,
Random and Auto-correct leave the entry alone: Equal and Random spread what
the locked entries leave over the others, evenly or at random, and
Auto-correct scales them so the reward adds up to 100%. While a reward does
not add up to 100% the file cannot be saved. The item picker, with each item's icon,
lists eleven groups in alphabetical order, each item in the game's own
inventory order: Arrows and bolts, Crafting materials, Food and boluses,
Greases, Key items (the seven that are used up, such as the Stonesword Key),
Other consumables, Perfumes, Pots, Runes, Throwables and Upgrade materials,
Shadow of the Erdtree items included. Left out: equipment, spells, Ashes,
remembrances, quest items, flask and slot upgrades, empty pots and bottles,
tools you keep, and anything the game never gives. Your save decides only your own
rewards.

## Compatibility with ER Merchant Editor and ER Summoning Editor

ER Multiplayer Editor,
[ER Merchant Editor](https://github.com/DrippingSoup22/ER_merchant_editor) and
[ER Summoning Editor](https://github.com/DrippingSoup22/ER_summoning_editor) can
edit the same decrypted save in any order, with the same result: they change
different tables, or different rows and fields of a shared table (all three
edit some goods), and each rebuilds and verifies the whole regulation. Each
editor's Reset to vanilla puts back only its own changes. Chain them: open the
file the previous editor wrote, and never save one editor's output over a file
another editor changed after you opened yours, or that editor's changes are
lost. Do not use ER PvP Mod builds older than 2.7: they compressed the
regulation in a way the game rejects.

## Limitations

- It does not open PC `.sl2` files, and it does not decrypt, encrypt or sign the
  PlayStation save container.
- The server's matchmaking rules and the player population still apply: faster
  local polling cannot create sessions or widen matchmaking ranges.
- The Gameplay and Rewards pages need the game's current regulation
  (11730034); on any other they are read-only.
- Area search count is labelled padding in the public param definitions; its
  meaning is community-inferred.
- No modified save can be guaranteed safe from online enforcement.

## Building from source

The required Go version is declared in `go.mod`.

```sh
go run ./cmd/ermultiplayereditor  # run the GUI
scripts/build-windows.sh          # the Windows release ZIP
```

Windows cross-compiles without cgo. [The design](docs/DESIGN.md) covers the
Linux build and how releases are made.

## Windows security note

Windows SmartScreen may show **Windows protected your PC** the first time the
unsigned program runs. To proceed, select **More info**, then **Run anyway**.

## License and attribution

Copyright (C) 2025-2026 DrippingSoup22. Free software under the GNU General
Public License, version 3 or (at your option) any later version; see
[LICENSE](LICENSE). The save format code is
[ER_shared](https://github.com/DrippingSoup22/ER_shared), whose regulation core
is adapted from the GPLv3
[EldenRing-SaveForge](https://github.com/oisis/EldenRing-SaveForge) by oisis.
The item icons are SaveForge's too, downscaled.
The PS4-compatible Zstandard frame follows
[SoulsFormats](https://github.com/JKAnderson/SoulsFormats); param definitions
come from [soulsmods/Paramdex](https://github.com/soulsmods/Paramdex). The Lora
and Cinzel fonts are under the SIL Open Font License; the palettes and fonts
follow ER Summoning Editor. Settings are kept in `er_multiplayer_editor/config.json`
in your user config folder.

ER Multiplayer Editor is not affiliated with FromSoftware or Bandai Namco.
