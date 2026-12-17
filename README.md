# Don't panic type!

A local typing trainer for English on Arch-based Linux, shipped as one Go binary with an embedded web UI. See [SPEC.md](SPEC.md).

## Requirements

- Go 1.22 or newer
- Node.js, only to run the JavaScript tests

## Usage

```sh
make build   # static binary in bin/dont-panic-type
make run     # build, start and open the browser
make test    # Go tests, go vet and JavaScript tests
make e2e     # end-to-end tests
```

Flags:

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:7777` | Loopback address (`127.0.0.1` or `localhost`); a random port is used if busy |
| `-no-open` | false | Do not open the browser |

## Data

Everything is stored in `$XDG_DATA_HOME/dont-panic-type/data.json` (fallback `~/.local/share`). If that file is corrupt, the app stops and leaves it untouched.
