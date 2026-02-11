# bouncing-squares-go

Tiny Ebiten program that simulates and draws a lot of bouncing squares.

## Run

### Option A: Make

```bash
make run
```

### Option B: Scripts

```bash
./scripts/run.sh
```

## Build

```bash
make build
./bin/bouncing-squares
```

## Notes

- Despite the folder name, this repo uses Ebiten (`github.com/hajimehoshi/ebiten/v2`), not SDL directly.
- Go source is laid out in the typical Go style: the executable entrypoint is in `cmd/bouncing-squares/`.
- Go toolchain:
  - User install: `/home/vega/.local/go/bin/go`
  - System install: `/usr/local/go/bin/go` (may not be on `PATH`)
