<div align="center">

# 📦&nbsp;&nbsp;go-foundation

**The shared, domain-agnostic foundation kit for modern Go services**

<br/>

<a href="https://github.com/mrz1836/go-foundation/releases"><img src="https://img.shields.io/github/release-pre/mrz1836/go-foundation?include_prereleases&style=flat-square&logo=github&color=black" alt="Release"></a>
<a href="https://golang.org/"><img src="https://img.shields.io/github/go-mod/go-version/mrz1836/go-foundation?style=flat-square&logo=go&color=00ADD8" alt="Go Version"></a>
<a href="https://github.com/mrz1836/go-foundation/blob/master/LICENSE"><img src="https://img.shields.io/github/license/mrz1836/go-foundation?style=flat-square&color=blue" alt="License"></a>

<br/>

<table align="center" border="0">
  <tr>
    <td align="right">
       <code>CI / CD</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-foundation/actions"><img src="https://img.shields.io/github/actions/workflow/status/mrz1836/go-foundation/fortress.yml?branch=master&label=build&logo=github&style=flat-square" alt="Build"></a>
       <a href="https://github.com/mrz1836/go-foundation/actions"><img src="https://img.shields.io/github/last-commit/mrz1836/go-foundation?style=flat-square&logo=git&logoColor=white&label=last%20update" alt="Last Commit"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Quality</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://codecov.io/gh/mrz1836/go-foundation"><img src="https://codecov.io/gh/mrz1836/go-foundation/branch/master/graph/badge.svg?style=flat-square" alt="Coverage"></a>
    </td>
  </tr>

  <tr>
    <td align="right">
       <code>Security</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://scorecard.dev/viewer/?uri=github.com/mrz1836/go-foundation"><img src="https://api.scorecard.dev/projects/github.com/mrz1836/go-foundation/badge?style=flat-square" alt="Scorecard"></a>
       <a href=".github/SECURITY.md"><img src="https://img.shields.io/badge/policy-active-success?style=flat-square&logo=security&logoColor=white" alt="Security"></a>
    </td>
    <td align="right">
       &nbsp;&nbsp;&nbsp;&nbsp; <code>Community</code> &nbsp;&nbsp;
    </td>
    <td align="left">
       <a href="https://github.com/mrz1836/go-foundation/graphs/contributors"><img src="https://img.shields.io/github/contributors/mrz1836/go-foundation?style=flat-square&color=orange" alt="Contributors"></a>
       <a href="https://mrz1818.com/"><img src="https://img.shields.io/badge/donate-bitcoin-ff9900?style=flat-square&logo=bitcoin" alt="Bitcoin"></a>
    </td>
  </tr>
</table>

</div>

<br/>
<br/>

<div align="center">

### <code>Project Navigation</code>

</div>

<table align="center">
  <tr>
    <td align="center" width="33%">
       🚀&nbsp;<a href="#-installation"><code>Installation</code></a>
    </td>
    <td align="center" width="33%">
       🧪&nbsp;<a href="#-examples--tests"><code>Examples&nbsp;&&nbsp;Tests</code></a>
    </td>
    <td align="center" width="33%">
       📚&nbsp;<a href="#-documentation"><code>Documentation</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
       🤝&nbsp;<a href="#-contributing"><code>Contributing</code></a>
    </td>
    <td align="center">
      🛠️&nbsp;<a href="#-code-standards"><code>Code&nbsp;Standards</code></a>
    </td>
    <td align="center">
      ⚡&nbsp;<a href="#-benchmarks"><code>Benchmarks</code></a>
    </td>
  </tr>
  <tr>
    <td align="center">
      🤖&nbsp;<a href="#-ai-usage--assistant-guidelines"><code>AI&nbsp;Usage</code></a>
    </td>
    <td align="center">
       ⚖️&nbsp;<a href="#-license"><code>License</code></a>
    </td>
    <td align="center">
       👥&nbsp;<a href="#-maintainers"><code>Maintainers</code></a>
    </td>
  </tr>
</table>
<br/>

## 🧩 About

**go-foundation** is the shared, **domain-agnostic** foundation kit used across several Go
services and projects. It exists to kill drift: instead of every service re-implementing the same
configuration, HTTP, persistence, and observability plumbing, that plumbing lives here once
and is consumed everywhere.

The module carries only generic building blocks — no business domain, no project-specific
naming. As the kit is assembled it exposes focused sub-packages:

- **`backoff`** — exponential retry-delay ladder (base, doubling, capped)
- **`cache`** — generic two-tier TTL cache for validating opaque secrets (bounded, DoS-guarded, injectable clock)
- **`clock`** — a `Clock` carried in the context (`WithClock`, `ClockFrom`, the wall clock when none is attached), with `FixedClock` and `SimulatedClock` for deterministic tests; standard library only, so no ORM or database driver comes with it
- **`config`** — application, database, logging, and AWS configuration types
- **`constants`** — shared HTTP constants: header names, content types, CORS values, and standardized error codes and messages
- **`crypto`** — auth primitives: HMAC/SHA-256 hashing, argon2id passwords, CSPRNG tokens (constant-time compares)
- **`ctxutil`** — request-ID context propagation helpers
- **`db`** — database connection helpers
- **`health`** — health-check helpers
- **`httpclient`** — outbound `*http.Client`s that are safe by default, for any SDK that takes a client or a transport:
  - rules enforced in the transport, on every request and every redirect hop: a scheme allowlist (HTTPS only, optionally), a host allowlist, and a dial-time address guard that refuses private, loopback, link-local, metadata, CGNAT, and other non-public addresses on the address actually dialed (`IsPublicAddress`)
  - per-phase timeouts, a bounded redirect policy with a re-check hook, response header and body size limits, no proxy unless enabled from the environment, and a minimum TLS version; contradictory options are refused
  - presets: `Pinned(host)` for one known API and `Guarded()` for destinations not known in advance
  - opt-in retries (exponential backoff with jitter, `Retry-After`, idempotent methods unless widened, bodies replayed through `GetBody`) and an observer hook that never sees headers, bodies, or query strings
  - `GetJSON`, `PostJSON`, `DoJSON`, `DecodeJSON`, and `ReadBody` with bounded reads, a `StatusError` that never holds the body, and errors without a URL's userinfo or query string (`RedactError`)
- **`httputil`** — JSON response and error helpers
- **`ids`** — `NewID`, a UUID v7 string that sorts in creation order; no ORM or database driver comes with it
- **`jsonpath`** — address values in a decoded-JSON tree via a small JSONPath subset
- **`lambda`** — AWS Lambda (API Gateway v2) ⇄ `net/http` adapter that writes responses as `net/http` does (the first final status wins; no body on 1xx, 204, 304, or HEAD)
- **`middleware`** — logging, recovery, and request-ID HTTP middleware
- **`models`** — persistence building blocks and input validation:
  - generic `BaseModel`, `Repository`, and `TemporalEdge` with append-only lifecycle helpers (`SupersedeEdge`, `EndEdge`, `EndEdgeAt`, `EndEdgeAtWith`, `SuppressEdge`, and `SupersedeCurrentEdge` and `SuppressCurrentEdge` for an edge that has ended); `Clock` and `NewID`, which are the `clock` and `ids` packages' own (both `WithClock`s use one context key); transaction helpers, with per-transaction statement timeouts on PostgreSQL (`WithinStatementTimeout`); a civil `Date`, and an approximate `ApproxDate` (a day, month, year, or decade, qualified as about, before, after, or between) with one EDTF text form for JSON and SQL
  - query options for `Repository`: `WithOrderBy` and `WithSelect` take only column names, never SQL, and `ParseSort` and `WithSort` sort by a client's choice through an allowlist of keys
  - email, phone, and person-name validation that accepts the ways people write them and returns one standard form, with a `ValidationError` that never includes the input:
    - `NormalizeEmail` — the mailbox mail is delivered to, the canonical address, and the alias root; unwraps `mailto:`, brackets, and quotes; strictness options (`StrictEmail`, `RejectQuotedLocal`, `RejectTrailingDot`, `RequireDottedDomain`)
    - `ParsePhone` — validates against the region's numbering plan (libphonenumber) and returns E.164 and international forms; ignores labels, punctuation, and `tel:`/`sms:` schemes; options for a default region, numbers in use only, and keypad letters
    - `NormalizePersonName` — NFC normalization with character-class and shape checks
- **`observability`** — structured logging initialization
- **`pagination`** — opaque keyset cursors (a full-precision time and an id, versioned) and `models.WithKeyset` to page a GORM query by them, so a page break never skips a row; whole-second cursors still decode
- **`ptr`** — generic pointer helpers (`To`, `Deref`, `DerefOr`)
- **`recurrence`** — DST-correct next-occurrence calculator for weekly recurring event patterns
- **`secrets`** — pluggable secret providers (env, AWS, mock), and `Value`, a secret that prints, logs, and marshals as `[REDACTED]` (every `fmt` verb, `slog`, JSON, text, XML), with a constant-time `Equal`
- **`sliceutil`** — generic slice helpers (order-preserving dedupe, set intersection)
- **`strtmpl`** — safe `{{name}}` placeholder substitution from layered value maps
- **`testutil`** — dependency-light generic test helpers (in-memory test database, test config, HTTP doer double, log recorder, free port); the HTTP doer double, log recorder, and free port also live in `testutil/httpfake`, `testutil/logtest`, and `testutil/nettest`, which import only the standard library; the testcontainers-backed PostgreSQL harness lives in the `testutil/pgtest` subpackage

> Project-specific naming — environment prefixes, database names, health messages, and infrastructure constants — intentionally stays in the consuming services, never in this module.

<br/>

## 📦 Installation

**go-foundation** requires a [supported release of Go](https://golang.org/doc/devel/release.html#policy).
```shell script
go get -u github.com/mrz1836/go-foundation
```

Get the [MAGE-X](https://github.com/mrz1836/mage-x) build tool for development:
```shell script
go install github.com/mrz1836/mage-x/cmd/magex@latest
```

<br/>

## 📚 Documentation

- **API Reference** – Dive into the godocs at [pkg.go.dev/github.com/mrz1836/go-foundation](https://pkg.go.dev/github.com/mrz1836/go-foundation)
- **Benchmarks** – Browse the [benchmark catalog](#benchmark-catalog) and compare runs with the [benchmark results](#benchmark-results) workflow
- **Test Suite** – Review both the [unit tests](foundation_test.go) (powered by [`testify`](https://github.com/stretchr/testify))

<br/>

<details>
<summary><strong><code>Repository Features</code></strong></summary>
<br/>

This repository includes 25+ built-in features covering CI/CD, security, code quality, developer experience, and community tooling.

**[View the full Repository Features list →](.github/docs/repository-features.md)**

</details>

<details>
<summary><strong><code>Library Deployment</code></strong></summary>
<br/>

This project uses [goreleaser](https://github.com/goreleaser/goreleaser) for streamlined binary and library deployment to GitHub. To get started, install it via:

```bash
brew install goreleaser
```

The release process is defined in the [.goreleaser.yml](.goreleaser.yml) configuration file.


Then create and push a new Git tag using:

```bash
magex version:bump push=true bump=patch branch=master
```

This process ensures consistent, repeatable releases with properly versioned artifacts and metadata.

</details>

<details>
<summary><strong><code>Pre-commit Hooks</code></strong></summary>
<br/>

Set up the Go-Pre-commit System to run the same formatting, linting, and tests defined in [AGENTS.md](.github/AGENTS.md) before every commit:

```bash
go install github.com/mrz1836/go-pre-commit/cmd/go-pre-commit@latest
go-pre-commit install
```

The system is configured via modular env files in [`.github/env/`](.github/env/README.md) and provides 17x faster execution than traditional Python-based pre-commit hooks. See the [complete documentation](http://github.com/mrz1836/go-pre-commit) for details.

</details>

<details>
<summary><strong><code>GitHub Workflows</code></strong></summary>
<br/>

All workflows are driven by modular configuration in [`.github/env/`](.github/env/README.md) — no YAML editing required.

**[View all workflows and the control center →](.github/docs/workflows.md)**

</details>

<details>
<summary><strong><code>Updating Dependencies</code></strong></summary>
<br/>

To update all dependencies (Go modules, linters, and related tools), run:

```bash
magex deps:update
```

This command ensures all dependencies are brought up to date in a single step, including Go modules and any tools managed by [MAGE-X](https://github.com/mrz1836/mage-x). It is the recommended way to keep your development environment and CI in sync with the latest versions.

</details>

<details>
<summary><strong><code>Build Commands</code></strong></summary>
<br/>

View all build commands

```bash script
magex help
```

</details>

<br/>

## 🧪 Examples & Tests

All unit tests run via [GitHub Actions](https://github.com/mrz1836/go-foundation/actions) and use [Go version 1.26.x](https://go.dev/doc/go1.26). View the [configuration file](.github/workflows/fortress.yml).

Run all tests (fast):

```bash script
magex test
```

Run all tests with race detector (slower):
```bash script
magex test:race
```

<br/>

## ⚡ Benchmarks

Every performance-sensitive path ships with a Go benchmark so changes can be **measured, not guessed**. Run them all:

```bash script
magex bench
```

…or with the standard toolchain (all packages, or a single one):

```bash
go test -bench=. -benchmem ./...
go test -bench=. -benchmem ./cache/...
go test -bench=BenchmarkCache_Eviction -benchmem ./cache/...
```

### Benchmark catalog

Every benchmark in the module, linked to its source. The name links jump straight to the function so you can see exactly what is measured.

| Package | Benchmark | Measures |
|---------|-----------|----------|
| `backoff` | [Exponential ladder](backoff/backoff_test.go#L102) | Retry delay at attempts 1 / 5 / 30 |
| `cache` | [Cache hit](cache/cache_test.go#L865) | Revalidating an already-cached secret (fast path) |
| `cache` | [Cache miss](cache/cache_test.go#L882) | Validating an unknown secret (loader + match scan) |
| `cache` | [Parallel reads](cache/cache_test.go#L897) | Concurrent cache hits under the read lock |
| `cache` | [Parallel mixed](cache/cache_test.go#L937) | Concurrent hits + occasional costly-scan miss (lock-free scan) |
| `cache` | [Eviction](cache/cache_test.go#L974) | Evicting the oldest ~10% of a full cache |
| `config` | [Load from env](config/load_test.go#L298) | Reflection-based env binding into a config struct |
| `crypto` | [SHA-256 hex](crypto/hmac_test.go#L74) | Deriving a cache key from an opaque token (16 / 256 / 4096 B) |
| `crypto` | [HMAC hex](crypto/hmac_test.go#L90) | Keyed hash of a high-entropy secret (16 / 256 / 4096 B) |
| `crypto` | [HMAC compare](crypto/hmac_test.go#L107) | Constant-time hex-tag comparison (equal path) |
| `crypto` | [Hash password](crypto/password_test.go#L116) | argon2id hashing at cheap / default OWASP params (deliberately costly) |
| `crypto` | [Verify password](crypto/password_test.go#L140) | argon2id decode + derive + constant-time compare |
| `crypto` | [Random token](crypto/random_test.go#L108) | CSPRNG opaque-token mint (16 / 32 / 64 B) |
| `ctxutil` | [Request ID → metadata](ctxutil/metadata_test.go#L175) | JSON merge + marshal on the request-id stamping path |
| `ctxutil` | [Request ID ← metadata](ctxutil/metadata_test.go#L187) | JSON unmarshal on the request-id extraction path |
| `httpclient` | [Build Pinned client](httpclient/client_test.go#L488) | Building a `Pinned` client with an option (validation + transport) |
| `httpclient` | [Pinned GET](httpclient/client_test.go#L501) | A GET to a local TLS server over a kept-alive connection, with an observer |
| `httpclient` | [Public address guard](httpclient/guard_test.go#L159) | Judging a public IPv4, a loopback, and a NAT64 address |
| `httpclient` | [Decode JSON](httpclient/helpers_test.go#L221) | Bounded read + decode of a small JSON response body |
| `httputil` | [Write JSON](httputil/httputil_test.go#L196) | Marshal + write of a JSON response body |
| `jsonpath` | [Eval path](jsonpath/jsonpath_test.go#L63) | Addressing a value by dotted / indexed / bracketed path |
| `lambda` | [API Gateway → net/http](lambda/adapter_test.go#L681) | Full request/response adapter round-trip |
| `middleware` | [Logging · large 200](middleware/logging_test.go#L481) | Logging a large successful response body |
| `middleware` | [Logging · request path](middleware/logging_test.go#L512) | Request/response log pair on the happy path |
| `middleware` | [Logging · error response](middleware/logging_test.go#L543) | Capturing + logging a 4xx/5xx body |
| `models` | [Normalize email](models/email_test.go#L198) | Email parse + normalization |
| `models` | [Normalize email · strict](models/email_options_test.go#L91) | Email parse + normalization with `StrictEmail` |
| `models` | [Normalize phone](models/phone_test.go#L78) | Regex-only E.164 normalization (deprecated) |
| `models` | [Parse phone](models/phone_parse_test.go#L311) | Sanitizing + numbering-plan parse of a formatted national number |
| `models` | [Normalize person name](models/person_name_test.go#L303) | NFC normalization + character-class and shape checks |
| `models` | [Generate slug](models/slug_test.go#L83) | URL-slug transform (package-scoped regexes) |
| `models` | [Parse sort](models/sort_test.go#L201) | Reading a client's sort against an allowlist of four keys |
| `pagination` | [Encode cursor](pagination/pagination_test.go#L150) | Encoding a timestamp cursor |
| `pagination` | [Decode cursor](pagination/pagination_test.go#L160) | Decoding a cursor string |
| `pagination` | [Encode keyset](pagination/keyset_test.go#L188) | Encoding a time-and-id cursor |
| `pagination` | [Decode keyset](pagination/keyset_test.go#L200) | Decoding a time-and-id cursor |
| `ptr` | [To](ptr/ptr_test.go#L42) | Boxing a value into a pointer (stack-allocated when it does not escape) |
| `ptr` | [Deref](ptr/ptr_test.go#L51) | Nil-safe dereference on the non-nil path |
| `recurrence` | [Parse HH:MM](recurrence/recurrence_internal_test.go#L51) | Hand-rolled start-time parse (hot path) |
| `recurrence` | [Parse pattern](recurrence/recurrence_internal_test.go#L60) | JSON decode of a recurrence pattern |
| `recurrence` | [Next occurrence](recurrence/recurrence_internal_test.go#L72) | Full parse + next-occurrence computation |
| `secrets` | [Value equal](secrets/value_test.go#L246) | Constant-time comparison of two 64-byte secrets |
| `sliceutil` | [Dedupe](sliceutil/sliceutil_test.go#L69) | Order-preserving dedupe at 16 / 256 / 4096 elements |
| `sliceutil` | [Intersect](sliceutil/sliceutil_test.go#L89) | Set intersection (full overlap) at 16 / 256 / 4096 elements |
| `strtmpl` | [Render](strtmpl/strtmpl_test.go#L80) | `{{placeholder}}` substitution at 3 / 24 / 192 placeholders |

### Benchmark results

To measure the impact of a change, capture a baseline before and after and compare with [`benchstat`](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) — it reports the delta and whether it is statistically significant, so you are not chasing noise:

```bash
go install golang.org/x/perf/cmd/benchstat@latest

# 1) baseline (e.g. on master), several runs for a stable distribution
go test -bench=. -benchmem -count=6 ./... > old.txt

# 2) after your change, from the same machine
go test -bench=. -benchmem -count=6 ./... > new.txt

# 3) compare
benchstat old.txt new.txt
```

Absolute `ns/op` depends on the host, so treat the numbers below as a **point-in-time reference**, not a contract — the durable signal is the `benchstat` delta between two runs on the same machine.

<details>
<summary><strong>Reference snapshot</strong> — Go 1.27.1 · Apple M1 Max · 2026-09-24</summary>
<br/>

| Benchmark | ns/op | B/op | allocs/op |
|-----------|------:|-----:|----------:|
| Exponential ladder (attempt=1) | 0.63 | 0 | 0 |
| Exponential ladder (attempt=5) | 4.99 | 0 | 0 |
| Exponential ladder (attempt=30) | 6.57 | 0 | 0 |
| Cache hit | 174 | 160 | 3 |
| Cache miss | 188 | 152 | 3 |
| Parallel reads | 154 | 160 | 3 |
| Parallel mixed | 2,833 | 167 | 3 |
| Eviction | 500,684 | 122,880 | 1 |
| Load from env | 3,901 | 1,320 | 37 |
| SHA-256 hex (16 B) | 106 | 128 | 2 |
| SHA-256 hex (4096 B) | 2,195 | 4,224 | 3 |
| HMAC hex (16 B) | 379 | 656 | 9 |
| HMAC hex (4096 B) | 2,466 | 4,736 | 9 |
| HMAC compare | 87.0 | 64 | 2 |
| Hash password (cheap) | 5,281,773 | 8,391,656 | 25 |
| Hash password (default OWASP) | 25,606,054 | 19,926,923 | 34 |
| Verify password (cheap) | 5,044,210 | 8,391,575 | 27 |
| Random token (32 B) | 309 | 128 | 3 |
| Request ID → metadata | 903 | 593 | 16 |
| Request ID ← metadata | 278 | 16 | 1 |
| Build Pinned client ⁴ | 846 | 2,536 | 36 |
| Pinned GET (local TLS) ⁴ | 50,053 | 8,834 | 101 |
| Public address guard (public IPv4) ⁴ | 71.0 | 0 | 0 |
| Public address guard (loopback) ⁴ | 5.32 | 0 | 0 |
| Public address guard (NAT64) ⁴ | 147 | 0 | 0 |
| Decode JSON ⁴ | 666 | 632 | 5 |
| Write JSON | 783 | 1,129 | 15 |
| Eval (dotted path) | 84.3 | 192 | 2 |
| Eval (bracketed path) | 112 | 224 | 3 |
| API Gateway → net/http | 688 | 1,448 | 15 |
| Logging · large 200 | 510,092 | 10,493,183 | 22 |
| Logging · request path | 3,234 | 6,295 | 24 |
| Logging · error response | 3,656 | 6,402 | 29 |
| Normalize email ² | 850 | 256 | 10 |
| Normalize email · strict ² | 760 | 264 | 11 |
| Normalize phone | 195 | 32 | 2 |
| Parse phone ¹ | 21,700 | 11,250 | 165 |
| Normalize person name | 240 | 56 | 2 |
| Generate slug | 1,812 | 518 | 15 |
| Parse sort ³ | 142 | 112 | 2 |
| Encode cursor | 16.8 | 16 | 1 |
| Decode cursor ³ | 23.2 | 0 | 0 |
| Encode keyset ³ | 59.4 | 160 | 2 |
| Decode keyset ³ | 54.5 | 48 | 1 |
| Ptr.To | 0.32 | 0 | 0 |
| Ptr.Deref | 0.32 | 0 | 0 |
| Parse HH:MM | 24.0 | 0 | 0 |
| Parse pattern | 329 | 48 | 1 |
| Next occurrence | 395 | 48 | 1 |
| Value equal ⁴ | 184 | 128 | 2 |
| Dedupe (16 elems) | 268 | 744 | 4 |
| Dedupe (4096 elems) | 49,729 | 180,544 | 18 |
| Intersect (16 elems) | 319 | 744 | 4 |
| Intersect (4096 elems) | 72,090 | 180,544 | 18 |
| Render (3 placeholders) | 457 | 32 | 3 |
| Render (192 placeholders) | 28,526 | 1,551 | 9 |

¹ Measured on 2026-10-04, on the same machine and Go version.
² Measured on 2026-10-04 with `Mailbox`, on the same machine and Go version. The benchmark's address is on an aliased domain (`googlemail.com`), which costs the one allocation more; an unaliased one doesn't.
³ Measured on 2026-10-10 with Go 1.27.2, on the same machine. The keyset benchmarks use a UUID id.
⁴ Measured on 2026-11-24 with Go 1.27.4, on the same machine.

</details>

<br/>

## 🛠️ Code Standards
Read more about this Go project's [code standards](.github/CODE_STANDARDS.md).

<br/>

## 🤖 AI Usage & Assistant Guidelines
Read the [AI Usage & Assistant Guidelines](.github/tech-conventions/ai-compliance.md) for details on how AI is used in this project and how to interact with the AI assistants.

<br/>

## 👥 Maintainers
| [<img src="https://github.com/mrz1836.png" height="50" width="50" alt="MrZ" />](https://github.com/mrz1836) |
|:-----------------------------------------------------------------------------------------------------------:|
|                                      [MrZ](https://github.com/mrz1836)                                      |

<br/>

## 🤝 Contributing
View the [contributing guidelines](.github/CONTRIBUTING.md) and please follow the [code of conduct](.github/CODE_OF_CONDUCT.md).

### How can I help?
All kinds of contributions are welcome :raised_hands:!
The most basic way to show your support is to star :star2: the project, or to raise issues :speech_balloon:.
You can also support this project by [becoming a sponsor on GitHub](https://github.com/sponsors/mrz1836) :clap:
or by making a [**bitcoin donation**](https://mrz1818.com/?tab=tips&utm_source=github&utm_medium=sponsor-link&utm_campaign=go-foundation&utm_term=go-foundation&utm_content=go-foundation) to ensure this journey continues indefinitely! :rocket:

[![Stars](https://img.shields.io/github/stars/mrz1836/go-foundation?label=Please%20like%20us&style=social&v=1)](https://github.com/mrz1836/go-foundation/stargazers)

<br/>

## 📝 License

[![License](https://img.shields.io/github/license/mrz1836/go-foundation.svg?style=flat&v=1)](LICENSE)
