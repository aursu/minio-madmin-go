# 02 — regenerated with msgp `v1.6.5-aursu.3`: recursive maps reserve nothing

Date: 2026-12-08. Follow-up of note 01.

## What

- `go.mod`: `replace github.com/tinylib/msgp => github.com/aursu/msgp
  v1.6.5-aursu.2` → `v1.6.5-aursu.3`; `go.sum` follows.
- All 32 `*_gen.go` files (16 and their tests) regenerated with the
  generator of that tag (`go generate -run 'go:generate msgp' ./...`).
  Only `metrics_gen.go` changes, and only in `RPCMetrics`:
  `ByDestination` and `ByCaller` (`map[string]RPCMetrics`) are made
  without a size hint in `DecodeMsg` and `UnmarshalMsg`, instead of with
  the count the header claims, capped at 1024. No hand edit to generated
  code.

## Why

`aursu.3` changes the generator for types that lead back to themselves
(aursu/msgp note 02): such a type has a header per nesting level, so the
1024-element reserve of note 01 is paid once per level, and a deep message
reserves far more than its size (measured there: up to 4,185 bytes
allocated per byte of input for a recursive map, about 20 with the
change). `RPCMetrics` is the one recursive msgp type in madmin-go; every
other generated method is byte-identical to `v3.0.110-aursu.1`.

Not reachable on the server today: `RPCMetrics` comes inside
`RealtimeMetrics`, which peers send as JSON. The regeneration keeps the
fork's generated code equal to what its pinned generator produces, which
is what the CI "Regenerate" step checks.

## Why not keep `aursu.2`

The CI step regenerates with the version of the `replace`, so the
generator and the code it checks move together; staying on `aursu.2`
would leave the recursive reserve in the one type that has it, for no
saving: nothing else in the module changes.

## Tests

`go build`, `go vet` and `go test ./...` on media-gw, Go 1.27.4: all
packages pass.
