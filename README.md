# chess-positions

A toolkit for enumerating, importing and analyzing chess positions.

## Components

- **generator** — enumerates piece placements on the board in order of increasing material and discards impossible ones using a set of validation rules. A complete enumeration is infeasible, so the generator works in slices by material and can resume after it is stopped or interrupted.
- **import** — reads games in PGN format (e.g. Lichess database dumps), replays them, checking every move, and saves the positions that occur in them to the database.
- **analysis** — links positions into a graph of moves and shows, for any position, which moves were played from it and how those games ended.
- **preview** — a web page that displays any board.

## Status

Early development: none of the components above is implemented yet. See the [roadmap](https://github.com/artman325/chess-positions/issues/1) for the plan and progress, and [docs/design.md](docs/design.md) for the design decisions.

This is primarily a learning project for Go.

## Building

Requires Go (see `go.mod` for the minimum version) and `make`.

```sh
make build
```

The binary is written to `bin/chess-positions`.

## License

MIT — see [LICENSE](LICENSE).