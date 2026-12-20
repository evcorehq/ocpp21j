# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Features

- The RPC framework of OCPP-J 2.1 (Part 4, section 4): `Parse` and the
  immutable message types `Call`, `CallResult`, `CallError`,
  `CallResultError` and `Send`, with `NewCall`, `NewCallResult`,
  `NewCallError`, `NewCallResultError` and `NewSend`; `MessageType` (Table
  3), `MessageId` (Table 4, at most 36 characters), `Action` with the 91
  actions of Part 2, and `ErrorCode` with the 12 codes of Table 9.
  `ErrorCodeMessageTypeNotSupported` is deprecated (errata 2026-09, item
  4.3). `Parse` returns `ErrUnsupportedMessageType` for a Message Type
  Number outside Table 3, so the application ignores the whole message
  (errata 2026-09, item 4.1). Every other broken rule is a
  `*ValidationError` that wraps `ErrInvalidMessage`. ([#3])
- The spec constants of OCPP-J 2.1: `WebSocketSubprotocol` ("ocpp2.1",
  section 3.1.2, Table 1), `ComponentOCPPCommCtrlr` and the variable names
  `KeyRetryBackOffRepeatTimes`, `KeyRetryBackOffRandomRange`,
  `KeyRetryBackOffWaitMinimum` and `KeyWebSocketPingInterval` (section 8).
  ([#4])
- `ChargingStationIdentity` and `NewChargingStationIdentity` check the
  identity of the connection URL (section 3.1.1): identifierString
  characters, no colon, at most 48 characters. `Equal` ignores case. Errors
  wrap `ErrInvalidChargingStationIdentity`. ([#4])

### Documentation

- `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `CLA.md`,
  `CODE_OF_CONDUCT.md`, `LICENSE` (MIT) and the package overview in
  `doc.go`. ([#2])

### Build System

- The Go module `github.com/evcorehq/ocpp21j`, with the shared tooling of
  the OCPP libraries: `golangci.yml`, `Makefile`, CI, Weekly and Weekly
  Security workflows, the release script and the Release workflow, and empty
  fuzz, race and benchmark suites. ([#1])

[Unreleased]: https://github.com/evcorehq/ocpp21j/commits/main
[#1]: https://github.com/evcorehq/ocpp21j/pull/1
[#2]: https://github.com/evcorehq/ocpp21j/pull/2
[#3]: https://github.com/evcorehq/ocpp21j/pull/3
[#4]: https://github.com/evcorehq/ocpp21j/pull/4
