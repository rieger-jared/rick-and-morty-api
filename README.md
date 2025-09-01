# Rick and Morty API — REST‑Compliant Fork (Gin)

> Derivative work based on the original project at https://x.com (placeholder; to be replaced later).

## About / Motivation

This project is a REST‑compliant fork of the original [API](https://rickandmortyapi.com). The motivation for this fork is simple:

- The original implementation is not fully REST‑compliant, which complicates integration and maintenance.
- There is no OpenAPI/Swagger documentation, making client auto‑generation and standard tooling harder.
- Partial or inconsistent REST semantics reduce the ability to cache

What this fork aims to provide:

- A clean, read‑only REST API exposing Characters, Locations, and Episodes.
- Predictable, resource‑oriented endpoints with consistent responses suitable for client generation.
- An OpenAPI 3 specification (via Swagger) so you can use standard generators and ecosystem tooling.
- Simple self‑hosting with zero external dependencies and no database to operate.

## Contributing

This is a data‑centric, read‑only API intended for learning, demos, and client generation.

- Data lives in dedicated in‑memory structures sourced from small embedded JSON files under `internal/data/`.
- Contributors can:
  - Update existing data (e.g., fix typos, add missing entries).
  - Submit pull requests introducing new read‑only data structures or fields where it makes sense.
- Documentation style: follow Gin Swagger conventions so the OpenAPI spec remains complete, accurate, and useful for generators.
- API scope: keep endpoints read‑only and REST‑compliant; avoid side‑effects and non‑standard behaviors.

## GraphQL / Extensions

- No GraphQL support is included out of the box.
- If you need GraphQL or other interfaces, you can layer adapters on top of the REST API using the provided OpenAPI spec (e.g., generate GraphQL from OpenAPI or map resolvers to these endpoints).
- The goal is to keep this layer simple and standards‑aligned so it’s easy to extend without changing the core.

## Usage

- Self‑hosting: this API is designed to be easy to run anywhere (local, container, or your favorite host). No external datastore is required.
- Hosted endpoint: an existing endpoint already serves this API (link to be added).
- Swagger / OpenAPI: interactive docs and the machine‑readable spec are available for inspection; no separate frontend is required.
  - Typical paths include `/swagger/index.html` for the UI and `/swagger/doc.json` for the raw spec.
- Client generation: use any OpenAPI‑compatible generator (e.g., for TypeScript, Kotlin, Swift, Python) to produce strongly‑typed clients and SDKs.

## Credits

- Original inspiration and data come from the upstream project(https://github.com/afuh/rick-and-morty-api).
- This fork focuses on REST compliance, predictable responses, and first‑class OpenAPI documentation to support tooling and client generation.
