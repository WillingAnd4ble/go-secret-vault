# go-secret-vault

A small in-memory secret store in Go, with AES-256-GCM encryption at the value layer.

> **Heads up:** this is a learning project — I built it to get comfortable with Go's `crypto/aes` and `crypto/cipher` packages and to practise small package layouts. It is not a production secret manager. The README below describes the current state and the things I know are still missing.

## What it does

Two small packages:

- **`encrypt`** — thin wrappers around `crypto/aes` + `crypto/cipher` for AES-256-GCM:
  - `Encrypt(plainText, key) -> (nonce, ciphertext, error)`
  - `Decrypt(nonce, ciphertext, key) -> (plaintext, error)`
- **`vault`** — an in-memory key/value store whose values are encrypted with the `encrypt` package:
  - `NewMemoryValue(name, secretKey) -> *Entry`
  - `(*Entry).Set(key, value)` / `(*Entry).Get(key)`

The whole project is `demo.go` + two package files — about 100 lines of Go in total.

## Run the demo

Requires Go 1.21+ (uses the standard library only).

```bash
go run .
```

The demo encrypts a value, prints the random nonce and the ciphertext so you can see encryption is actually happening, then stores the same value through the vault API and reads it back:

![Demo output showing plaintext, nonce, ciphertext, and decrypted value](images/demo.png)

## Project layout

```
.
├── go.mod
├── demo.go             # Entry point — small usage example
├── encrypt/
│   └── cipher.go       # AES-256-GCM encrypt / decrypt
└── vault/
    └── vault.go        # In-memory KV store backed by encrypt
```

## Status — still ongoing

This is a work in progress. Known gaps I'd want to fix next:

- **Persistence.** Values live in memory only; the vault disappears when the process exits. Adding a file-backed store (JSON blob, BoltDB, ...) is the obvious next step.
- **Key derivation.** The `Entry.encodingKey` field is reserved for a future PBKDF2/argon2 step that would let users supply a passphrase instead of a raw 32-byte AES key. Not implemented yet.
- **Tests.** There aren't any. Round-tripping `Encrypt`/`Decrypt` would be a sensible first test.
- **CLI.** Right now usage is via the Go API. A small `cmd/` binary that takes `set` / `get` subcommands would make it usable.

## Notes

- The demo key in `demo.go` is a literal 32-byte value committed to source on purpose — it's a demo, not a credential. For a real use case the key would come from the environment or a KDF.
