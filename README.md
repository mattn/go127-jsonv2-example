# go127-jsonv2-example

An example of `encoding/json/v2` and `encoding/json/jsontext`, which joined the
standard library in Go 1.27.

- `encoding/json/v2` — `Marshal` / `Unmarshal` and friends take variadic
  `Options` to control behavior. Defaults are stricter than v1: it rejects
  **duplicate object member names** and **invalid UTF-8**.
- `encoding/json/jsontext` — a lower-level API that treats JSON as a sequence of
  `Token` / `Value`. Options such as `WithIndent` live here.

The existing `encoding/json` (v1) is now reimplemented on top of v2 with its
behavior preserved, so migration is not required. You can opt out of the v2
backing with `GOEXPERIMENT=nojsonv2`.

```sh
go run .
```
