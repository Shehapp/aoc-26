# AOC 2026

Run a solver with either `go run . 1 2` or `go run . day 1 part 2`. If a day
has only one part, `go run . day 1` runs it automatically.

Each solver lives in `day_<day>/part_<part>/` as a Go `main` package and
exports `func Solve()`. The runner builds the selected package as a Go plugin,
loads `Solve`, then runs it with `day_<day>/` as the working directory. Put
that day's `input.txt` in the day directory.