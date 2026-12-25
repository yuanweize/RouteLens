# Maintenance audit — 2026-12-25

Baseline: v2.4.0 (`8b5e9e27f9aad763bef5a30b9fdc63cab2fd16a6`). The existing feature set, default branch and MIT license are preserved.

## Changes

- Dependency maintenance: npm audit reported 23 findings before updates (1 critical, 15 high, 6 moderate, 1 low). After compatible updates and the i18next/typescript-eslint dependency upgrades, npm audit reports zero findings.
- Security: exact loopback/same-origin CORS checks; JWT algorithm, expiry and subject requirements; atomic initial administrator creation and fail-closed database errors; SSH key text normalization; escaped network metadata in chart tooltips.
- Reliability: null-safe API lists, typed trace/history data, stale target-response handling, polling cleanup, and a working CLI version flag.
- Developer workflow: reproducible npm install, automatic version manifest preparation, scoped Go test packages, lint in the Go workflow.

## Verification

- `npm ci`, `npm run lint`, `npm run build`, and `npm audit` completed successfully in an isolated cloud checkout. No lint errors remain; the large chart/vendor bundle warning remains.
- `go mod verify`, Go tests, `go vet`, server build and `--version` passed both before and after the Go 1.26.12 / QUIC 0.59.1 security update. Tests cover exact origin matching, auth/setup flow, concurrent first-user creation and JWT rejection cases.
- Browser smoke: Chromium loaded the real built frontend against an isolated loopback fixture; first-admin setup and dashboard navigation passed, desktop 1280×800 and mobile 390×844 rendered without uncaught page errors. No real network probes were run.
- No production endpoint, deployment, release, or GitHub Actions success is asserted. The source branch is for review.

## Remaining items and release gates

- Official `govulncheck` found 42 reachable findings on Go 1.26.0, 10 after updating the Go toolchain to 1.26.12, and **9** after upgrading `quic-go` to 0.59.1. The remaining reachable advisories are GO-2026-7052, 6617, 6612, 6611, 6603 (x/net); GO-2026-6355, 6354, 5932 (x/crypto); GO-2026-5970 (x/text). An attempted compatible module graph with x/crypto 0.62, x/net 0.65 compiled neither the server nor API because the legacy self-updater transitively imports removed `golang.org/x/crypto/openpgp`. The trial was reverted; never disable the updater merely to satisfy the scanner. Plan a maintained self-updater migration preserving verified release checks, update the remaining modules and re-run all tests before production release. The frontend scan does not cover Go findings.
- Existing SSH probes store secrets in the application database and skip host-key checking. A compatibility-aware credential migration and known-host enrollment are required for an improvement; see [SECURITY.md](../SECURITY.md). No credentials or hosts were inspected.
- Full interactive feature coverage, physical network smoke testing and full-history secret scanning are not claimed. A pattern scan of the current tracked source found no obvious private-key headers or common GitHub/AWS credential formats; this is not a comprehensive secret scan.
