# agentic-x402-facilitator

An x402 v2 facilitator: verifies and settles `exact` payments (EIP-3009 or Permit2) from a relayer wallet held in Vault, free for registered 6022 agent addresses. Works alone: no plugin, skill or outside file needed.

<!-- Shared rules: same text in every repo. Change it everywhere or nowhere; exceptions go under "This repo". -->

## Code style

- **Comments**: one line, only the non-obvious: a why, an invariant, a contract between packages. Two lines at most on an interface or its methods. Start with the identifier name. Doc comments sit on the port: the implementation keeps its type comment and those on private helpers, its methods carry none. Your first draft has too many: cut it.
- **Names**: a dependency takes its full type name, without the package or `Interface`: `EnsPublisherInterface` is `ensPublisher`, `*settings.AgentIdentitySettings` is `agentIdentitySettings`. `logger`, `client`, `ctx` and local domain values (`agent`, `tokenId`) stay short. Name a port after the domain concept, not the mechanism.
- **Helpers**: a private helper is a method on the type that uses it, not a package-level `func`. Only exceptions: `New...`, `Add<Module>Configuration` and its `provide...` helpers, enum and lookup helpers, `helpers/` and `utils/` packages, the API of a deliberate utility package. A package-level `var` is only for an immutable value a `const` cannot express.
- **Lines** stay under 120 characters (`make fmt`). Shorten a long comment, never wrap it.

## Boundaries

Hexagonal: a domain package holds `configurations/ services/ services/interfaces/ repositories/ models/ settings/ use_cases/`; adapters are sibling packages implementing its ports.

- **Domain logic lives in the domain package only.** Adapters translate, nothing else.
- **Inbound adapters are transport only** (controllers, listeners, consumers, MCP tools): decode, call exactly one use case, map the result. No business logic and no validation rule: those live in the use case.
- **Use cases are the entry points**: they return `(*response, error)` or `error`, depend only on ports, and know no framework type.
- **One owner per tier-service.** A dependency that does I/O, reaches an external system or is cross-cutting infrastructure has one owner package and a port; nothing else imports its library. An import found elsewhere is a leak: fix it, don't spread it. Pure code is not a boundary: `samber/lo`, stdlib, go-ethereum value types, generated contract bindings, `abi` encoding and `crypto` math.
- **OpenTelemetry** is imported only by a module's `metrics/` and `traces/` packages and the telemetry bootstrap. Others use the `interfaces/` port. A new metric is a method on that type and its interface. Constructors fall back to a noop meter.
- **Domains never import each other**, nor a `*_host`. Bridge adapter `<a>_<b>` is called by `a` only and enters `b` through its use cases, never its repositories or service ports; `b` calling `a` is a separate `<b>_<a>`. Adapters keep port implementations in `services/`, conversions in `mappers/`.
- **Shared infrastructure stays generic**: per-case behavior is a strategy in a dig group, not a branch.
- **Types**: `models/` holds persisted entities and their enums. Another port type lives in its port's `*_interface.go`, and tests build it as a literal. Use case requests and responses own their fields, never a model or port struct; convert only in `To...` and `From...`.
- **New behavior**: define or extend the port, write the domain logic, implement the port in its adapter, wire it in `configurations/`. For a feature across domains, get that layout approved before coding.

## Tests

- **Every new behavior ships with its test in the same change.** Apply these rules to every test file you touch, without asking.
- **Unit tests** (`tests/<package>_unit_tests/`) start no server and mock every port, metrics and traces included. **Integration tests** (`tests/<package>_integration_tests/`) run against a real server (Postgres, Vault, Redis, anvil) through `container_builders`, which needs Docker, or an `httptest` server. They stay out of the unit run.
- **HTTP adapters**: only a client or transport is tested against `httptest`, as an integration test. Everything else, a service included, mocks the client.
- **Blockchain adapters**: a test that reaches a chain is an integration test on anvil, with contracts deployed from Solidity fixtures, never a fake JSON-RPC server. A case anvil cannot produce stays untested.
- **Structure**: `when_<behavior>_test.go`, one file and one suite per public method, nested `Given...` (conditions) and `Should...` (one outcome, no condition in the title). Givens follow the code: validation, dependencies in call order, success last. Build the request at Given level, expectations in a per-Given `initSuite`. gomock, testify, `model_builders`.
- **`BeforeEach` only builds the suite**: it captures nothing. A case that checks a call asserts it with its own expectation.
- **One `t.Run` per case**: no table-driven cases, loops or concatenated titles, no duplicate Given.
- **Test behavior where it lives, once.** Don't add controller, body-binding, `configurations/` or data-migration tests; existing ones stay. Validation rules only in the request's test; the use case keeps one invalid-request Given.
- **Assert the outcome the title names** (error type and code, or the field), never a bare `assert.Error`.
- **One wording per situation**: reuse the titles existing tests use for the same case. Similar flows (a use case and the client it calls, sibling operations) use the same Givens in the same order.
- **Valid Ethereum addresses are random** (`common_tests.RandomEthAddress()` where it exists); only invalid ones stay literal.
- **Mocks are generated, never hand-written**, into `tests/<domain>_mocks/`. Run `make mocks` after any interface change ([`deepsearch-mockgen-cli`](https://github.com/FournyP/deepsearch-mockgen-cli)).

## Cross-cutting

- **DI**: `go.uber.org/dig`. Each module exposes `Add<Module>Configuration(container)`, wired in the host's `configurations/di_configuration.go`. `configurations/` is wiring only: logic found there moves to `helpers/` or `services/`, with its test.
- **Config**: `koanf`. Every setting works from both `appsettings*.json` and env (`JWT__SIGNING_KEY` is `jwt.signing_key`). A new one has a tag, a default in the `New...` constructor, its unit in its name (`*_seconds`) and a checked env override. The settings a domain reads live in its own `settings/`. Settings structs mirror the JSON tree, one struct per section: `payment.receive` is `PaymentReceiveSettings`. A new key joins its section's struct, never a sibling loaded from a sub-key.
- **Errors**: fail with concrete types from `common/errors`; shared sentinels live there too. They are mapped to a status and logged once, at the boundary: no logger in a use case just to log a returned error. A hidden cause is logged, never sent to the caller. Adapters pass domain errors through unchanged and remap only transport or unexpected failures. Prefer a plain error to a clever fallback.
- **Secrets** a service stores live in Vault; those it is configured with come from the environment. Never in a database row, a committed file or a log.
- **Logging**: `go.uber.org/zap`, injected.
- **One owner per rule**: a validation rule several use case requests share lives in one base request struct they embed and call first. Sibling requests validate the same field the same way.
- **Code lives in the narrowest package that uses it.**
- **Docs match behavior**: Swagger, where the repo has it, declares every header a route reads and every status it returns. Regenerate docs and clients after a change.

## Before handing work back

- [ ] Tests for every new behavior; mocks, docs and clients regenerated.
- [ ] No library imported outside its owner, no logic in an inbound adapter, no import between domains.
- [ ] Comments cut to one line; new settings work from JSON and env.
- [ ] `make fmt`, `make build`, `make lint` and `make test` pass.

<!-- End of shared rules. -->

## This repo

### Tier-services

| Tier-service | Sole owner | Others use |
|---|---|---|
| Shared state and locks (go-redis) | `x402_facilitator_redis` | service ports |
| HTTP transport (fiber) | `x402_facilitator_mvc`, `common/mvc`, `x402_facilitator_host` | `(*response, error)` from use cases |
| Blockchain RPC (go-ethereum) | `x402_facilitator_blockchain` | service and repository ports; EIP-712 hashing may live in the domain |
| Secrets (Vault) | `x402_facilitator_vault` | credential-store ports |
| Metrics, traces (OpenTelemetry) | each module's `metrics/` and `traces/`, `common/host_configurations`, `common/observability` | the `interfaces/` port |

Hosts export metrics through `common/observability.ChangedMetricExporter`, which skips an export when nothing was recorded since the last one, so an idle host can sleep. `telemetry_configuration.go` is the same file in every 6022-labs Go service: pass what one service needs to `ConfigureTelemetry` as a `TelemetryOption` defined in that service only.

### Conventions

- **Error statuses**: `common/mvc.ErrorWriter` maps and logs them, and is also the fiber `ErrorHandler`. `ValidationError`/`BadRequestError`: 400, `UnavailableError`: 502, `InternalError` or a plain error: 500. 500s and 502s log their hidden `Cause` and answer a fixed message. Controllers answer 200 on success.
- **x402 exception**: a refused payment is not an HTTP failure. `/verify` and `/settle` answer 200 with `isValid`/`success` false and a reason code (`common/errors.InvalidPaymentError` → response), an unserved payee included. `self_payment` and `payer_limit_reached` are ours, the others come from the spec.
- Requests fail only on an unreachable chain/registry/Redis/Vault, a settlement already in flight or a spent gas budget (502), a malformed body (400), too many requests from an IP (429), or an internal error (500).
- **Settings**: `koanf` tags sit on a private raw struct, and the `New...` constructor computes every derived value (durations as `time.Duration` fields). No computing methods on settings.

### How it works

- Modules: `x402_facilitator` (domain; x402 wire types live in `use_cases/requests` and never reference `models` (each method's strategy maps them onto `models.Payment`), reason codes in `models/enums`, EIP-712 hashing in `helpers`), `x402_facilitator_blockchain` (RPC, relayer transactions, agent registry lookup), `x402_facilitator_redis` (shared cache and locks), `x402_facilitator_vault` (relayer key), `x402_facilitator_mvc`, `x402_facilitator_host`.
- Scales horizontally: shared state lives in Redis, never in process memory (the IP rate limit alone is per instance):
  - Payee lookup cache, payer limit and gas budget counters.
  - `SettlementGuard`: a per-authorization lock while broadcasting, then the tx hash with the signed terms (other terms under the same nonce are refused) until `validBefore` (at least the lock TTL, at most an hour). It is checked after the local signature check (so only the signer's own request reads it), before the full verification, and again under the lock; `/verify` refuses an authorization already sent; a retry gets that tx as pending, or as already settled (never `success: true`, which would pay a replay).
  - The relayer's per-chain send lock and each signed tx kept per nonce: the next nonce is the first one from `PendingNonceAt` with no kept tx, resending the kept ones on the way so a lost one is put back; signing and sending have their own deadlines inside the lock TTL.
- `settlement.lock_ttl_seconds` must exceed every chain's `MaxSettlementDuration`, checked at startup.
- Only `exact`, settled per `assetTransferMethod` by an `AssetTransferMethodStrategyInterface` (dig group `asset_transfer_method_strategies`): it reads its payload from the request, checks the signature and its on-chain state, and builds the relayer's `TransferCall`. The verifier, the settle use case and the `TransferSubmitter` stay method-agnostic. `eip3009` calls `transferWithAuthorization(v,r,s)`, with the EIP-712 domain from `tokens.<chain>.<address>`, never the request's `extra`; `permit2` calls `x402ExactPermit2Proxy.settle`. A token lists its methods in `asset_transfer_methods`. New method = enum value + wire fields in `requests` + its case in `PaymentRequest.Payer` + one strategy provided in that dig group.
- Accepts only the v2 payload: `accepted` is required and must match the submitted requirements (no legacy top-level `scheme`/`network`).
- `access.agents_only`: payTo must be a registered EVM address of a 6022 agent, found through `AgentCollectionsManager.findAgentByAddress` on every configured chain that has one (manager addresses baked in `agent_collections_managers.json`); startup refuses any mix of testnet and mainnet across the configured chains (`chains.<id>.testnet`, required on every chain).
- Bindings: `make abi` (abigen). Integration tests (`make integration-test`) deploy the contracts in `tests/x402_facilitator_blockchain_integration_tests/fixtures` on anvil.
