# Maintenance audit — 2026-12-25

Baseline: v2.4.0 (`8b5e9e27f9aad763bef5a30b9fdc63cab2fd16a6`). The existing feature set, default branch and MIT license are preserved.

## Changes

- Dependency maintenance: npm audit reported 23 findings before updates (1 critical, 15 high, 6 moderate, 1 low). After compatible updates and the i18next/typescript-eslint dependency upgrades, npm audit reports zero findings.
- Security: exact loopback/same-origin CORS checks; JWT algorithm, expiry and subject requirements; atomic initial administrator creation and fail-closed database errors; SSH key text normalization; escaped network metadata in chart tooltips.
- Reliability: null-safe API lists, typed trace/history data, stale target-response handling, polling cleanup, and a working CLI version flag.
- Developer workflow: reproducible npm install, automatic version manifest preparation, scoped Go test packages, lint in the Go workflow.

## Verification

- `npm ci`, `npm run lint`, `npm run build`, and `npm audit` completed successfully in an isolated cloud checkout. No lint errors remain; the large chart/vendor bundle warning remains.
- `go mod verify`, Go tests, `go vet`, server build and `--version` passed under Go 1.26.0. Tests cover exact origin matching, auth/setup flow, concurrent first-user creation and JWT rejection cases.
- Browser smoke: Chromium loaded the real built frontend against an isolated loopback fixture; first-admin setup and dashboard navigation passed, desktop 1280×800 and mobile 390×844 rendered without uncaught page errors. No real network probes were run.
- No production endpoint, deployment, release, or GitHub Actions success is asserted. The source branch is for review.

## Remaining items and release gates

- Official `govulncheck` identified 42 reachable findings from Go 1.26.0 and three dependencies, including Go standard-library fixes up to 1.26.12. Confirm availability of patched Go / dependency versions, update in a separate verified step and re-scan before production release. The frontend scan does not cover these findings.
- Existing SSH probes store secrets in the application database and skip host-key checking. A compatibility-aware credential migration and known-host enrollment are required for an improvement; see [SECURITY.md](../SECURITY.md). No credentials or hosts were inspected.
- Full interactive feature coverage, physical network smoke testing and full-history secret scanning are not claimed. A pattern scan of the current tracked source found no obvious private-key headers or common GitHub/AWS credential formats; this is not a comprehensive secret scan.
