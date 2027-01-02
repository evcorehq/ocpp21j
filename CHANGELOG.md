# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Bug Fixes

- `DecodeRequest` and `DecodeResponse` keep the hour of a `startSchedule` when
  `useLocalTime` is true. The spec says to disregard the offset then (Part 2,
  Datatypes, section 2.19; K01.FR.90). Before, `10:00:00+02:00` became
  `08:00:00Z`, which is another local time.
  ([#48](https://github.com/evcorehq/ocpp21j/issues/48),
  [#49](https://github.com/evcorehq/ocpp21j/pull/49))
- `DecodePayload` accepts a zero with a large exponent, such as `0e500`, as 0 in
  a field of the type decimal (section 2.1.4). Before, it refused it.
  ([#46](https://github.com/evcorehq/ocpp21j/pull/46))
- `Sign` refuses an Action that is empty or only "-Signed" (section 7.1). Before,
  it returned a message that `ExtractSigned` refuses.
  ([#46](https://github.com/evcorehq/ocpp21j/pull/46))
- `Sign` returns an error that wraps `ErrInvalidSignature` when the signer
  returns an R or S that does not fit ES256 (RFC 7518, section 3.4). Before, it
  panicked, or signed with a wrong value.
  ([#46](https://github.com/evcorehq/ocpp21j/pull/46))

## [1.2.2] - 2026-12-31

### Bug Fixes

- `ExtractSigned` checks the member `header`, the JWS Unprotected Header. It
  refuses one that is empty or no JSON object, `crit`, and a name that is also
  in the JWS Protected Header (section 7.1; RFC 7515, sections 4.1.11 and
  7.2.1). Before, it did not look at the member.
  ([#44](https://github.com/evcorehq/ocpp21j/pull/44))
- `ExtractSigned` refuses an Action with "-Signed" twice: the part before it is
  not the Action of a normal message (section 7.1).
  ([#44](https://github.com/evcorehq/ocpp21j/pull/44))
- `Parse` checks half of a surrogate pair, such as `"\ud83d"`, for each element.
  The error of a Payload names the MessageType and the `MessageId` again, so the
  application can answer the message. Before, it could not (section 4.1.2).
  ([#40](https://github.com/evcorehq/ocpp21j/pull/40))
- `ExtractSigned` refuses a `<SignedPayload>` with a line break in a base64url
  text, or with a JWS Protected Header that is not UTF-8 (section 7.1; RFC 7515,
  section 5.2).
  ([#40](https://github.com/evcorehq/ocpp21j/pull/40))
- `Sign` and `Signature.Verify` return an error for an EC key with no point.
  They did panic.
  ([#40](https://github.com/evcorehq/ocpp21j/pull/40))
- `ExtractSigned` refuses a `<SignedPayload>` whose `protected`, `payload` or
  `signature` is `null` (section 7.1; RFC 7515, section 7.2.1).
  Before, it read `null` as empty text.
  ([#41](https://github.com/evcorehq/ocpp21j/pull/41))
- `DecodeRequest` refuses a PublishFirmwareStatusNotificationRequest with status
  Published and no location: "Required if status is Published" (Part 2,
  Messages, section 1.61.1). The rule is the one of `ocpp21messages` v1.2.2.
  ([#45](https://github.com/evcorehq/ocpp21j/pull/45))
- `DecodeRequest` and `DecodeResponse` accept a dateTime with a leap second,
  such as `2016-12-31T23:59:60Z` (RFC 3339, section 5.7), and `DecodeRequest`
  accepts a `randomizedDelay` in a reported profile with the purpose
  ChargingStationExternalConstraints (Smart Charging, K01.FR.95). The rules are
  the ones of `ocpp21types` v1.2.0.
  ([#45](https://github.com/evcorehq/ocpp21j/pull/45))

### Build System

- Each pull request runs the strictness suite of `ocpp-conformance`: rules of the
  OCPP spec against the real engine, built with the change. `AGENTS.md` says what
  to do when a rule fails.
- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.
- By default, `make test-fuzz` runs each target for a number of inputs, not for
  a time. With a time, Go can fail when no input failed.

## [1.2.1] - 2026-12-30

### Bug Fixes

- The error of `DecodeRequest` and `DecodeResponse` joins at most 100 faults,
  and `Parse` keeps no more elements than a message can have. One frame of 1 MiB
  could take 727 MiB of memory.
- Half of a surrogate pair, such as `"\ud800"`, is not valid JSON text. It was
  read as U+FFFD, so the answer to a CALL had another MessageId (section 4.1.4).
- `EncodeRequest` and `EncodeResponse` refuse a customData name that is not
  UTF-8 (section 4.1.2).
- A whole number with an exponent over 100, such as `1e101`, is an integer out
  of range: PropertyConstraintViolation, not TypeConstraintViolation. `0e101` is
  0.
- `Sign` and `Signature.Verify` return an error for a nil key pointer. They
  panicked.
- An integer with a huge exponent, such as `1e9223372036854775807`, is out of
  range. It made `DecodeRequest` and `DecodeResponse` panic.

### Documentation

- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- Use the main commits of `ocpp21types` and `ocpp21messages`.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [1.2.0] - 2026-12-29

### Bug Fixes

- A message that goes towards the Charging Station with a decimal of more than
  six decimal places is refused with `PropertyConstraintViolation` (Part 2,
  Generic, section 2.1.4). A decimal that the station reports keeps its full
  resolution. The rule is in ocpp21messages v1.2.0.

### Build System

- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.

## [1.1.1] - 2026-12-28

### Documentation

- The package has a runnable example that answers a message: it reads the
  JSON text, checks the payload, builds the answer and writes it.
- Every internal package has a README, written from its Go comments by
  `make readmes`. CI fails when one is out of date (`make lint-readmes`).

### Build System

- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

## [1.1.0] - 2026-12-26

### Features

- `ValidationError` has the new fields `MessageType` and `MessageId`: the
  type and the message ID of the message that `Parse` rejected, so that the
  application can answer a CALL that has a fault with a CALLERROR, and a
  CALLRESULT that has one with a CALLRESULTERROR.

### Build System

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.

### Tests

- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit or functional) set by its name and build
  constraint. The tests of `tests/`, `tests_fuzz/`, `tests_benchmark/` and
  `tests_race/` move beside the code, without build tags, so plain
  `go test ./...` runs every level, every fuzz seed and the race tests. CI
  runs every level under `-race`, holds the package to 90% coverage and
  checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-integration`, `test-coverage-html`,
  `lint-levels`. `make test-all` is gone; `make test` replaces it. No API
  change. ([#19])

## [1.0.0] - 2026-12-20

The first stable release. It holds OCPP-J 2.1 (OCPP 2.1 Edition 2, Part 4)
with the errata sheet 2026-09: the five message structures, the Charging
Station identity, the signed messages and the configuration variable names,
and a codec for the 181 payloads of `ocpp21messages` v1.1.0. Tests check
every payload against the official JSON schemas of Part 3, and fuzz, race
and benchmark suites cover the codec.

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
- The payload codec (Part 3, the JSON schemas): `DecodeRequest`,
  `DecodeResponse`, `EncodeRequest` and `EncodeResponse`, with the type sets
  `RequestPayload` and `ResponsePayload`, for the core messages Authorize,
  BootNotification, ClearCache, DataTransfer, GetLocalListVersion,
  Heartbeat, SendLocalList and StatusNotification. Each broken rule is a
  `*PayloadError` that names the ErrorCode of Table 9: `FormatViolation`,
  `ProtocolError` (a field that the schema does not define, section 9),
  `OccurrenceConstraintViolation`, `TypeConstraintViolation` (also for an
  optional field that is `null`, `{}` or `[]`, section 4.1.5) or
  `PropertyConstraintViolation`. `customData` keeps any field next to
  `vendorId`. ([#5])
- The payload codec for the provisioning messages: ClearVariableMonitoring,
  CustomerInformation, GetBaseReport, GetLog, GetMonitoringReport,
  GetReport, GetVariables, LogStatusNotification, NotifyCustomerInformation,
  NotifyEvent, NotifyMonitoringReport, NotifyReport, Reset,
  SetMonitoringBase, SetMonitoringLevel, SetNetworkProfile,
  SetVariableMonitoring and SetVariables. ([#6])
- The payload codec for the security messages: CertificateSigned,
  DeleteCertificate, Get15118EVCertificate, GetCertificateChainStatus,
  GetCertificateStatus, GetInstalledCertificateIds, InstallCertificate,
  SecurityEventNotification and SignCertificate. ([#7])
- The payload codec for the transaction messages: CancelReservation,
  ChangeAvailability, GetTransactionStatus, MeterValues,
  RequestStartTransaction, RequestStopTransaction, ReservationStatusUpdate,
  ReserveNow, TransactionEvent, TriggerMessage and UnlockConnector. ([#8])
- The payload codec for the tariff and cost messages:
  ChangeTransactionTariff, ClearTariffs, CostUpdated, GetTariffs,
  NotifySettlement, NotifyWebPaymentStarted, SetDefaultTariff and
  VatNumberValidation. ([#9])
- The payload codec for the smart charging messages: ClearChargingProfile,
  ClearedChargingLimit, GetChargingProfiles, GetCompositeSchedule,
  NotifyAllowedEnergyTransfer, NotifyChargingLimit, NotifyEVChargingNeeds,
  NotifyEVChargingSchedule, NotifyPriorityCharging,
  PullDynamicScheduleUpdate, ReportChargingProfiles, SetChargingProfile,
  UpdateDynamicSchedule and UsePriorityCharging. ([#10])
- The payload codec for the firmware and display messages:
  ClearDisplayMessage, FirmwareStatusNotification, GetDisplayMessages,
  NotifyDisplayMessages, PublishFirmware, PublishFirmwareStatusNotification,
  SetDisplayMessage, UnpublishFirmware and UpdateFirmware. ([#11])
- The payload codec for the DER control, battery swap and periodic event
  stream messages: AdjustPeriodicEventStream, AFRRSignal, BatterySwap,
  ClearDERControl, ClosePeriodicEventStream, GetDERControl,
  GetPeriodicEventStream, NotifyDERAlarm, NotifyDERStartStop,
  NotifyPeriodicEventStream, OpenPeriodicEventStream, ReportDERControl,
  RequestBatterySwap and SetDERControl. ([#12])
- Signed messages (section 7): `Sign` wraps a `Call` or a `Send` in a
  signed message with the Action `<Action>-Signed` and a Flattened JWS
  JSON Serialization as its Payload, signed with ES256, RS256 or RS384
  (`SignatureAlgorithm`, section 7.3) and with the optional `x5t#S256`
  header (section 7.4). `ExtractSigned` returns the encapsulated message and
  its `Signature`, and `Signature.Verify` checks it; a bad signature wraps
  `ErrInvalidSignature`. `Action.IsSigned` reports a signed Action. Only a
  CALL and a SEND can be signed, because the spec gives no format for a
  signed CALLRESULT. ([#13])

### Documentation

- `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `CLA.md`,
  `CODE_OF_CONDUCT.md`, `LICENSE` (MIT) and the package overview in
  `doc.go`. ([#2])

### Tests

- The 181 JSON schemas of Part 3 are copied to `tests/testdata/schemas`.
  Every full test payload meets its schema, and the decoder rejects each
  payload that the schema rejects: a missing required field, an undefined
  field and a value of the wrong JSON type, at every path. ([#14])
- The fuzz, race and benchmark suites cover the payload codec:
  `FuzzPayloads` checks that each of the 181 decoders returns a
  `*PayloadError` or a message that encodes to stable JSON text,
  `TestRace_Payloads` runs the codec from many goroutines at once, and
  `BenchmarkPayloads` and `BenchmarkParse` measure the codec and `Parse`.
  ([#15])

### Build System

- The Go module `github.com/evcorehq/ocpp21j`, with the shared tooling of
  the OCPP libraries: `golangci.yml`, `Makefile`, CI, Weekly and Weekly
  Security workflows, the release script and the Release workflow, and empty
  fuzz, race and benchmark suites. ([#1])
- The module requires `github.com/evcorehq/ocpp21messages` v1.1.0 and
  `github.com/evcorehq/ocpp21types` v1.1.0, the module paths of the two
  libraries in the evcorehq organization. ([#17])

[Unreleased]: https://github.com/evcorehq/ocpp21j/compare/v1.2.2...HEAD
[1.2.2]: https://github.com/evcorehq/ocpp21j/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/evcorehq/ocpp21j/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/evcorehq/ocpp21j/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/evcorehq/ocpp21j/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/evcorehq/ocpp21j/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/evcorehq/ocpp21j/releases/tag/v1.0.0
[#1]: https://github.com/evcorehq/ocpp21j/pull/1
[#2]: https://github.com/evcorehq/ocpp21j/pull/2
[#3]: https://github.com/evcorehq/ocpp21j/pull/3
[#4]: https://github.com/evcorehq/ocpp21j/pull/4
[#5]: https://github.com/evcorehq/ocpp21j/pull/5
[#6]: https://github.com/evcorehq/ocpp21j/pull/6
[#7]: https://github.com/evcorehq/ocpp21j/pull/7
[#8]: https://github.com/evcorehq/ocpp21j/pull/8
[#9]: https://github.com/evcorehq/ocpp21j/pull/9
[#10]: https://github.com/evcorehq/ocpp21j/pull/10
[#11]: https://github.com/evcorehq/ocpp21j/pull/11
[#12]: https://github.com/evcorehq/ocpp21j/pull/12
[#13]: https://github.com/evcorehq/ocpp21j/pull/13
[#14]: https://github.com/evcorehq/ocpp21j/pull/14
[#15]: https://github.com/evcorehq/ocpp21j/pull/15
[#17]: https://github.com/evcorehq/ocpp21j/pull/17
[#19]: https://github.com/evcorehq/ocpp21j/pull/19
