# aoc2026

My attempts at [Advent of Code 2026](https://adventofcode.com/2026).

## How to Run

Run a day at a time:

```sh
# from root
go run ./dayXX ./inputs/dayXX.txt
```

Run all days:

```sh
for d in $(ls -d -- day*); do
    echo
    echo "Running $d..."
    go run ./$d ./inputs/$d.txt
    echo "----------------"
done
```

## How to test

```sh
for d in $(ls -d -- */ | grep -v inputs); do
    echo "Testing $d..."
    go test ./$d/...
done
```
