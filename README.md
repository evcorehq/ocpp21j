# ocpp21j

[![CI](https://github.com/evcorehq/ocpp21j/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp21j/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp21j.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp21j)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp21j)](https://goreportcard.com/report/github.com/evcorehq/ocpp21j)
[![codecov](https://codecov.io/gh/evcorehq/ocpp21j/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp21j)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp21j?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go implementation of OCPP-J 2.1, the JSON over WebSockets implementation
guide of the Open Charge Point Protocol 2.1 (Edition 2, Part 4), with the
errata sheet 2026-09. It parses, builds and validates the messages that a
Charging Station and a CSMS exchange.

> **Status:** Stable - v1.0.0. The module holds all of Part 4 and a codec
> for the 181 payloads of Part 3, checked against the official JSON schemas.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

`ocpp21j` holds the RPC framework of OCPP-J 2.1 (Part 4, section 4): the
five message structures, the message type numbers, the message ID, the error
codes of `CALLERROR` and `CALLRESULTERROR`, and the JSON form of the payload
of each message (Part 3, the JSON schemas). It also holds the Charging
Station identity of section 3.1.1, the signed messages of section 7 and the
configuration variable names of section 8. It is transport agnostic: the JSON
can come from a WebSocket, a message broker or a file.

The OCPP 2.1 libraries split the spec by part. A rule belongs only to the
library of the part that states it:

| Library | Part of OCPP 2.1 |
|---|---|
| [`ocpp21types`](https://github.com/evcorehq/ocpp21types) | Part 2, datatypes and enumerations, and their rules |
| [`ocpp21messages`](https://github.com/evcorehq/ocpp21messages) | Part 2, section 1 Messages, and the rules of their fields |
| [`ocpp21j`](https://github.com/evcorehq/ocpp21j) | Part 4, OCPP-J: JSON encoding, message structures, schemas, `CALLERROR` and `CALLRESULTERROR` |

Every library follows its spec with the published errata. Where the
libraries and the spec disagree, the spec wins: open an issue.

## The message structures

The OCPP-J 2.1 message structures (Part 4, section 4.2, Table 3):

```text
CALL            (2): [<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
CALLRESULT      (3): [<MessageTypeId>, "<MessageId>", {<Payload>}]
CALLERROR       (4): [<MessageTypeId>, "<MessageId>", "<errorCode>",
                      "<errorDescription>", {<errorDetails>}]
CALLRESULTERROR (5): [<MessageTypeId>, "<MessageId>", "<errorCode>",
                      "<errorDescription>", {<errorDetails>}]
SEND            (6): [<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
```

OCPP 2.1 adds `CALLRESULTERROR` (the answer to a `CALLRESULT` that the
receiver cannot process) and `SEND` (a message that gets no answer). A
message with any other type number is ignored as a whole (errata 2026-09,
item 4.1).

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI runs the tests on the
  latest Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp21j
```

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/).
v1.0.0 is the first stable release. The module path has no major-version
suffix: it stays `github.com/evcorehq/ocpp21j`. [CHANGELOG.md](CHANGELOG.md) lists
each change and how to upgrade.

## Usage

### Parse an incoming message

```go
message, err := ocpp21j.Parse(data)
if errors.Is(err, ocpp21j.ErrUnsupportedMessageType) {
    // Errata 2026-09, item 4.1: ignore the whole message, do not answer.
    return nil
}
if err != nil {
    // Each broken rule is a *ocpp21j.ValidationError with the element,
    // the spec text of the rule and its section.
    return err
}

switch message := message.(type) {
case ocpp21j.Call:
    fmt.Println(message.MessageId(), message.Action()) // 19223201 BootNotification
case ocpp21j.CallResult:
    // the response to the Call with the same MessageId
case ocpp21j.CallError:
    fmt.Println(message.ErrorCode(), message.ErrorDescription())
case ocpp21j.CallResultError:
    // the error response to the CallResult with the same MessageId
case ocpp21j.Send:
    // an unconfirmed message: never answer it (section 4.2.4)
}
```

### Build a CALLERROR

```go
messageId, err := ocpp21j.NewMessageId("162376037")
if err != nil {
    return err
}

callError, err := ocpp21j.NewCallError(
    messageId,
    ocpp21j.ErrorCodeNotSupported,
    "SetDisplayMessageRequest not supported",
    json.RawMessage(`{}`),
)
if err != nil {
    return err
}

data, err := json.Marshal(callError)
// [4,"162376037","NotSupported","SetDisplayMessageRequest not supported",{}]
```

`NewCall`, `NewCallResult`, `NewCallResultError` and `NewSend` build the
other message types in the same way.

### Decode and encode a payload

```go
call, _ := message.(ocpp21j.Call)
if call.Action() == ocpp21j.ActionBootNotification {
    request, err := ocpp21j.DecodeRequest[bootnotification.Request](
        call.Payload(),
    )
    if payloadErr, ok := errors.AsType[*ocpp21j.PayloadError](err); ok {
        // payloadErr.ErrorCode is the ErrorCode of Table 9 for the
        // CALLERROR, for example TypeConstraintViolation.
        return answerWithCallError(call.MessageId(), payloadErr.ErrorCode)
    }
    fmt.Println(request.Reason()) // PowerUp
}

payload, err := ocpp21j.EncodeResponse(response) // a bootnotification.Response
if err != nil {
    return err
}

callResult, err := ocpp21j.NewCallResult(call.MessageId(), payload)
```

The decoder reads every field with the constructors of `ocpp21types` and
`ocpp21messages`, so a decoded message meets every rule of Part 2. It maps
each fault to an ErrorCode of Table 9:

| Fault | ErrorCode |
|---|---|
| Not valid JSON, or not a JSON object or null | `FormatViolation` |
| A field that the JSON schema does not define (section 9) | `ProtocolError` |
| A required field is missing, or a list has too few or too many items | `OccurrenceConstraintViolation` |
| A field has the wrong JSON type, or an optional field is `null`, `{}` or `[]` (section 4.1.5) | `TypeConstraintViolation` |
| A value that its type or message does not allow | `PropertyConstraintViolation` |

`customData` takes any field next to `vendorId` (section 9).

### Sign and verify a message

```go
// key is a crypto.Signer: a P-256 ECDSA key for ES256, or an RSA key of
// 2048 bits or more for RS256 and RS384 (section 7.3). certificate holds
// its public key and gives the "x5t#S256" header (section 7.4); nil
// leaves it out.
signed, err := ocpp21j.Sign(call, ocpp21j.SignatureAlgorithmES256, key, certificate)
if err != nil {
    return err
}
// [2,"19223201","BootNotification-Signed",{"protected":"...","payload":"...","signature":"..."}]

// On receipt: Action().IsSigned() tells a signed CALL or SEND apart.
normal, signature, err := ocpp21j.ExtractSigned(message)
if err != nil {
    return err
}
// Section 7.2: checking the signature is optional.
if err := signature.Verify(publicKey); err != nil {
    // errors.Is(err, ocpp21j.ErrInvalidSignature)
}
```

Section 7 leaves three points open. The signed message keeps the 4 elements
of section 4.2 (no `{<Extension>}` element). Only a `CALL` and a `SEND` can
be signed, because a `CALLRESULT` has no Action to append "-Signed" to. The
header field keeps the spelling `OCPPMessageTypedId` of section 7.1: `Sign`
writes the Message Type Number, and `ExtractSigned` accepts the Message Type
Number or the MessageId. The package doc lists the details.

### Check the Charging Station identity

```go
// The connection URL wss://csms.example.com/ocppj/RDAM%7C123, after the
// application decodes the path:
identity, err := ocpp21j.NewChargingStationIdentity("RDAM|123")
if err != nil {
    // identifierString characters, no ':', at most 48 characters
    // (section 3.1.1). The CSMS SHOULD answer with HTTP 404 (section 3.3).
    return err
}
```

`WebSocketSubprotocol` is "ocpp2.1", and `ComponentOCPPCommCtrlr` with the
`Key...` constants names the variables of section 8.

## Development

[AGENTS.md](AGENTS.md) lists the tools and commands, and
[CONTRIBUTING.md](CONTRIBUTING.md) the rules and the pull request process.

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The tests sit beside the
code, in the root package, and the level of a file comes from its name and
its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples and most fuzz targets are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. Here they read the schemas and the
  sample payloads in `testdata/`, or use fake signers.

Plain `go test ./...` runs every level and each fuzz target over its seeds.
`make check` runs what CI checks; `make test` runs every level once under
the race detector, holds the package to 90% statement coverage, and then
fuzzes each target for `FUZZ_TIME`.

## License

MIT, see [LICENSE](LICENSE). Contributions are accepted under the
[Contributor License Agreement](CLA.md).
