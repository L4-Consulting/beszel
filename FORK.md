# L4 Consulting Fork — Beszel

**Fork:** `L4-Consulting/beszel`
**Upstream:** `henrygd/beszel`
**Base version:** v0.18.7

## Purpose

This fork extends Beszel with federal-grade hardening for fleet observability in production environments. Modifications are tracked as targeted patches on top of the upstream v0.18.7 release.

## L4 Patches

| Patch | Description | Status |
|-------|-------------|--------|
| P2.2 | Opt-in TLS verification on agent WebSocket | Planned |
| P2.3 | SHA256 checksum verification on update | Planned |

## Release Strategy

All patches are built on top of v0.18.7 and tagged as `l4-v0.18.7-hardened-*` releases. Each release is an additive build — all upstream features are preserved.

## Branch Convention

- `main` — tracks upstream main (rebased periodically)
- `task/P2.X` — individual patch branches
- `l4-v0.18.7-hardened` — integration branch for the hardened release
- `l4-v0.18.7-hardened-*` — release tags

## Building

```bash
make build
```
