# Security Policy

## Supported Versions

| Version        | Supported |
| -------------- | --------- |
| latest release | yes       |
| older releases | no        |

## Reporting a Vulnerability

Do not open a public issue for a security problem. Report it privately through a [GitHub security advisory](https://github.com/LarsArtmann/complaints-mcp/security/advisories/new).

Include the vulnerability type, steps to reproduce, the impact and a proof of concept if you have one.

| Phase            | Timeline                    |
| ---------------- | --------------------------- |
| Initial response | Within 48 hours             |
| Triage           | Within 72 hours             |
| Disclosure       | Coordinated, within 90 days |

## What this program does with data

- Complaints are stored as plain JSON files with mode `0600` in the data directory and are never sent anywhere.
- The server writes to stdout only to answer its MCP client; logs go to stderr.
- It runs with the permissions of the user who starts it and writes only inside the data directory.

Report anything that makes it write elsewhere, expose stored text to another process, or execute input.

## Security Practices

How the codebase is engineered against untrusted input:

- **No network listener** — the server speaks MCP over stdio only, started by its MCP client. Nothing can reach it over a port.
- **Bounded input** — every tool argument has a maximum length in its JSON schema and is validated again in the domain layer before anything is stored; an identifier must be a canonical UUID.
- **Input never becomes a path** — stored files are named after the server-generated UUID, never after submitted text, so no argument can direct a write outside the data directory.
- **No shell** — the only external program is `git`, called with fixed arguments for `config` lookups and a timeout, never through a shell.
- **Narrow file permissions** — the data directory is created with mode `0750` and each complaint with `0600`.
- **CI gates** — every push builds, runs `go vet` and the full test suite under the race detector.
