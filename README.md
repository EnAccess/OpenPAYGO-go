<p align="center">
  <a href="https://github.com/EnAccess/OpenPAYGO-go">
    <img
      src="https://enaccess.org/wp-content/uploads/2024/02/OpenPAYGO-Graphics-GitHub-2240-×-800.svg"
      alt="OpenPAYGO"
      width="640"
    >
  </a>
</p>
<p align="center">
    <em>OpenPAYGO is an Open Source ecosystem to enable pay-as-you-go functionality in new devices and products.</em>
</p>
<p align="center">
  <img
    alt="Project Status"
    src="https://img.shields.io/badge/Project%20Status-beta-orange"
  >
  <img
    alt="GitHub Workflow Status"
    src="https://img.shields.io/github/actions/workflow/status/EnAccess/OpenPAYGO-go/.github/workflows/check.yaml"
  >
  <a href="https://github.com/EnAccess/OpenPAYGO-go/blob/main/LICENSE" target="_blank">
    <img
      alt="License"
      src="https://img.shields.io/github/license/EnAccess/OpenPAYGO-go"
    >
  </a>
  <a href="https://pkg.go.dev/github.com/EnAccess/OpenPAYGO-go" target="_blank">
    <img
      alt="Go Reference"
      src="https://pkg.go.dev/badge/github.com/EnAccess/OpenPAYGO-go.svg"
    >
  </a>
</p>

---

# OpenPAYGO - Go library

This repository contains the **Go** implementation of OpenPAYGO technologies, to run on your server or device.

Server-side tasks:

- generating OpenPAYGO tokens
- decoding OpenPAYGO metrics payloads

Device-side tasks:

- decoding OpenPAYGO tokens
- generating OpenPAYGO metrics payloads

## Installation

Requires Go 1.22 or later.

```sh
go get github.com/EnAccess/OpenPAYGO-go
```

## Usage

### Generating tokens (server side)

```go
import "github.com/EnAccess/OpenPAYGO-go/token"

key, err := token.ParseKey("bc41ec9530f6dac86b1a29ab82edc5fb")
if err != nil {
    return err
}
cfg := token.Config{Key: key, StartingCode: 516959010} // StartingCode 0 derives it from the key

// lastCount is the count of the last token generated for this device (0 for the first).
tok, err := token.Encode(cfg, lastCount, token.AddTime, 7) // add 7 days
if err != nil {
    return err
}
// Give tok.Code to the customer, and store tok.Count as the device's new lastCount.
```

`Config` also has `ValueDivider`, `RestrictedDigitSet` (tokens with the digits 1 to 4 only)
and `Extended` (12-digit tokens carrying values up to 999999).
The token types are `token.AddTime`, `token.SetTime`, `token.DisablePAYG` and `token.CounterSync`.

### Decoding tokens (device side)

```go
decoded, err := token.Decode(cfg, code, lastCount, usedCounts)
switch {
case errors.Is(err, token.ErrAlreadyUsed):
    // a valid token, already entered
case err != nil:
    // an invalid token
default:
    // apply decoded.Type and decoded.Value,
    // then store decoded.Count and decoded.UsedCounts
}
```

## Documentation

OpenPAYGO documentation is hosted on [https://enaccess.github.io/OpenPAYGO-docs/](https://enaccess.github.io/OpenPAYGO-docs/).

## OpenPAYGO ecosystem feature availability

The OpenPAYGO ecosystem offers a range of features to implement pay-as-you-go services.
Each programming language library implements them separately,
and not all libraries implement the full range of features yet.

The **OpenPAYGO Go library** supports the following features:

| Feature                     | Status               |
| --------------------------- | -------------------- |
| OpenPAYGO Token (standard)  | ✅                   |
| OpenPAYGO Token (extended)  | ✅                   |
| OpenPAYGO Metrics           | ❌ (not implemented) |

Other OpenPAYGO libraries:

- [OpenPAYGO-python](https://github.com/EnAccess/OpenPAYGO-python)
- [OpenPAYGO-js](https://github.com/EnAccess/OpenPAYGO-js)

## Development

```sh
go test ./...
golangci-lint run ./...
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to contribute.

## Support

- [OSEA Discord](https://discord.osea-community.org/) (`#openpaygo` channel)
- [EnAccess](https://enaccess.org/)
