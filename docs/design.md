# Design

Decisions recorded for the project. The plan lives in the [roadmap](https://github.com/artman325/chess-positions/issues/1).

## Terminology

- **placement** — which piece stands on which of the 64 squares, nothing else (the first field of FEN).
- **board** — the in-memory type that holds a placement.
- **position** — a placement plus side to move, castling rights and en passant square.

One board can correspond to several positions.

## Board formats

| format | where | used by |
|---|---|---|
| mailbox: array of 64 squares, piece code 0–12 | memory | all code: validators, preview, moves, generator |
| FEN | input/output | humans, tests, preview URL, import |
| compact: 8-byte occupancy mask + 4 bits per piece (9–24 bytes) | disk | storage only |

- Conversions happen only at the boundaries; inside the program there is one model.
- One canonical record of a board is stored; everything else is computed.
- Bitboards (12 × 64-bit, one per piece type and colour) — later, only if move generation or enumeration becomes too slow.
- Square numbering: a1 = 0 … h8 = 63; index = (rank − 1) × 8 + file (a = 0).

## Enumeration space

- Each side always has exactly one king. Enumeration starts with two kings (3,612 placements) and adds one piece at a time, in order of increasing material.
- Every placement has coordinates **material + rank**, with a one-to-one mapping in both directions (rank/unrank). The numbering must stay stable forever.
- Coordinates are computed for a board from any source (generator, game, image); they link everything together.

## Generator

- Generates placements only and does **not** write boards to the database: any board can be restored from its coordinates.
- Output per material: total, rejected by each rule, requiring promotion, valid; sample boards per rule and random valid ones for the preview; a checkpoint.
- Checkpoint: material + rank, written every N iterations or seconds, atomically (temporary file + rename).
- Full output only behind a flag and only for small materials (up to 3–4 pieces).
- Coverage is an aggregate: unique boards of a material in the database / valid placements of that material according to the generator.

A complete enumeration is infeasible (about 4.8 × 10⁴⁴ legal positions, Tromp's estimate), so the generator works in slices and can resume.

## Validators

- **Material** (before enumeration; a failing material is skipped entirely): at most 8 pawns per side; pawns + extra pieces ≤ 8 (promotion budget); at most 32 pieces.
- **Placement** (every board): adjacent kings; pawns on the 1st or 8th rank; both kings in check; same-coloured bishops (requires promotion); and so on.
- Verdict: impossible / possible only with promotion / statically valid. Reachability of a statically valid placement is not proven (that would be retrograde analysis).
- Architecture: an interface plus a registry. Each rule lives in its own file, implements "board → verdict" and registers itself in a shared list (like `database/sql` drivers). The `plugin` package is not used.
- Castling and en passant are not properties of a placement; they are checked at the position and game-history level.

## Import

- Importer interface: any format → a common stream "game → sequence of positions". First PGN, then FEN lists, later images.
- PGN moves are in SAN, which requires legal move generation: castling, en passant, promotion, king not left in check.
- Each game is replayed with every move checked; malformed games are rejected with a reason and their boards do not reach the database.
- Large data source: Lichess monthly dumps (`.zst`), read as a stream.

## Preview

- Web page: `net/http` + `html/template`, board as SVG. Plus an 8×8 text output in the terminal for debugging.
- `/board?fen=…` shows any board; generator output can be browsed by material and rank; rejection samples are shown on the statistics page.

## Storage

- SQLite (single file, no server); MySQL only if it becomes a bottleneck.
- Placements are first stored as FEN text, later in the compact format with before/after measurements.

### Schema (draft)

- **boards**: id; placement (unique); material (`KRk`); rank (for large materials over 64 bits — blob or computed on demand, to be decided); needs_promotion.
- **positions**: id; board_id; side_to_move; castling (4 bits); ep_square; counters games / white_wins / draws / black_wins. Unique on (board_id, side_to_move, castling, ep_square).
- **games**: id; import_id; main tags (white, black, date, event, result…), the rest in one field; moves_hash (protection against re-import); status / reject_reason.
- **game_moves**: key (game_id, ply); move in unambiguous notation (`e2e4`); position_id after the move.
- **edges** (move graph aggregated over all games): key (from_position_id, move); to_position_id; count, white_wins, draws, black_wins.
- **imports**: file, time, accepted / rejected, offset for resuming.
- **gen_stats** (material, total, valid, requiring promotion, done), **gen_rejects** (material, rule, count), **gen_samples** (material, rank, rule); checkpoint (table or file).

Most of the volume is `game_moves` (~80 plies per game; a monthly Lichess dump is ~10⁸ games → ~10¹⁰ rows). Open question: always store the moves of each game, or write only `games` and `edges` for large dumps.