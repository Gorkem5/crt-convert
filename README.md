# crt-convert

A small command line tool for **combat results tables** (CRTs), the odds/die-roll
grids used by hex-and-counter wargames. It converts a table between a few file
formats without losing anything, lints it, and tells you how the columns actually
behave once you factor in the dice.

Written because balance tweaks to a CRT usually live in a spreadsheet, a forum
post and a rules PDF at the same time, and they drift.

## Build

Needs Go 1.22 or newer. No dependencies outside the standard library.

```
go build -o crt-convert .
go test ./...
```

## Usage

```
crt-convert convert [-from fmt] [-to fmt] [-o file] [-collapse] [file]
crt-convert roundtrip file...
crt-convert check [-strict] file...
crt-convert stats file...
```

Formats are `text` (`.crt`, `.txt`), `csv`, `json` and `md` (`.md`). The format is
guessed from the extension; use `-from` / `-to` when reading stdin or writing to
stdout.

```
$ crt-convert convert -to md testdata/bastogne.crt
$ crt-convert convert -o skirmish.json testdata/skirmish.crt
$ crt-convert convert -collapse -to text skirmish.json
$ cat table.csv | crt-convert convert -from csv -to json
```

### `roundtrip`

Pushes each file through every writer and reader and compares the result with the
original. Prints `ok` or the first difference. Exit status 1 on any failure.

### `check`

Reports mistakes that are probably typos:

- rolls missing for the dice, or rolls that can't happen
- odds columns out of order, duplicated, or mixing ratios (`3:1`) and differentials (`+2`)
- a result that is *worse* for the attacker than the column to its left
- columns that go up and down with the roll
- neighbouring columns with identical results

```
$ crt-convert check testdata/sloppy.crt
testdata/sloppy.crt: error: no row for roll 6
testdata/sloppy.crt: error: odds columns out of order: 5:1 comes before 4:1
testdata/sloppy.crt: warning: roll 2: 2:1 (AR) is worse for the attacker than 1:1 (NE)
...
```

Errors fail the run; warnings only fail it with `-strict`.

### `stats`

Combines the table with the dice distribution (1d6, 2d6, ...) and prints, per
column, expected step losses, chance of elimination / retreat / no effect, and a
rough "score" with the step between neighbouring columns. Handy for spotting a
column that barely improves on the one before it.

```
$ crt-convert stats testdata/bastogne.crt
Bastogne Winter CRT, 1d6

  odds  att steps  def steps  P(AE)  P(DE)  P(AR)  P(DR)  P(NE)  score   step
   1:2       0.17       0.00  33.3%   0.0%  33.3%  16.7%  16.7%  -2.50
   1:1       0.17       0.17  16.7%   0.0%  33.3%  16.7%  16.7%  -1.17  +1.33
...
```

## File formats

Native text:

```
# comments start with #
name: Bastogne Winter CRT
dice: 1d6
odds: 1:2 1:1 2:1
1   | AE | AR | DR
2-3 | AR | DR | D1
```

Rolls can be ranges. CSV has `# name:` / `# dice:` lines on top and a `roll,...`
header row. Markdown is a pipe table preceded by a heading and a `Dice:` line.
JSON has `name`, `dice`, `odds` and `rows: [{roll, results}]`. Samples are in
`testdata/`.

Result codes: `NE` (or `-`), `AE`/`DE` (attacker/defender eliminated), `AR`/`DR`
(retreat), `A<n>`/`D<n>` (step losses), `EX` / `EX<n>` (exchange). Join them with
`/`, e.g. `D1/DR`.

## Known limitations

- Only the codes above. Games with "bounce", "engaged", "ZOC" results etc. need
  code changes in `internal/table/result.go`.
- The balance score (`internal/analyze/score.go`) is a rough guess: an
  elimination is worth 6, a step 2, a retreat 1, and `EX` counts as zero. It's
  for ordering results, not a real evaluation of the game.
- Dice are summed (`NdM`), no d66, no "roll two dice, read as tens and units".
- Odds columns are labels only; the tool doesn't know how your game rounds odds.
- Output of `stats` is text only for now.
- Only UTF-8 input (a BOM is fine).

## License

MIT
