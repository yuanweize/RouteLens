# Security Policy

## Supported Versions

Only the latest stable release line (v2.4.x) of RouteLens receives security updates.

| Version | Supported          |
| ------- | ------------------ |
| 2.4.x   | :white_check_mark: |
| < 2.4   | :x:                |

## Deployment security

RouteLens is a single-administrator self-hosted application. Complete first-time
setup through a trusted network; use HTTPS behind a reverse proxy or private
VPN and restrict access to the management interface. Set a random JWT secret
and protect the SQLite database and its backups with filesystem permissions.
SSH target credentials are stored in the database; diagnostic SSH connections
currently do not verify server host keys. Use dedicated least-privilege
measurement accounts over a trusted network, not production administrator keys.
Host-key verification remains a separate compatibility-sensitive improvement.

## Reporting a Vulnerability

The RouteLens team takes the security of our network observability platform seriously. If you believe you have found a security vulnerability in RouteLens, please report it to us responsibly.

### How to Report

- **Do NOT report security vulnerabilities via public GitHub issues.**
- Please report vulnerabilities via [GitHub Security Advisories](https://github.com/yuanweize/RouteLens/security/advisories/new) or by sending an email directly to `security@eurun.top` or the project maintainer.
- Include detailed steps to reproduce the vulnerability, sample configurations, or proof of concept.
- I aim to acknowledge valid security reports as soon as practical, investigate the root cause, and coordinate a patch.
