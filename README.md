# AOC 2026

Run a solver with `./run.sh 1 2` or `./run.sh day 1 part 2`. If a day has only
one part, `./run.sh day 1` runs it automatically. To debug a solver with Delve,
use `./run.sh -g 1 2` (or `./run.sh -g day 1 part 2`).

Each solver lives in `day_<day>/part_<part>/` as a Go `main` package and
exports `func Solve()`. The runner builds the selected package as a Go plugin,
loads `Solve`, then runs it with `day_<day>/` as the working directory. Put
that day's `input.txt` in the day directory.