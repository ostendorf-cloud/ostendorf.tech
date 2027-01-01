---
status: accepted
date: 2027-01-01
---

# Serve the API on its own host

## Context

The browser called the API at `/api/v1/...` on the host of the site. A proxy had to remove the prefix, and an Ingress has no portable way to do that. The owner decided on 2027-01-01 that the API of every site and app lives at `api.<domain>`.

## Options

- `/api` on the host of the site: one host and no CORS, but a rewrite in every proxy.
- `api.<domain>`: no rewrite and the same paths everywhere, but a second host with its own record and certificate, and CORS.

## Decision

The API has its own host, `https://api.<domain>/v1/...`, set in `api.publicHost` of the chart. With an empty value it stays at `/api` on the host of the site, for an installation with one host.

CORS allows the origin of the site and no other one, without credentials. The API answers the preflight requests itself.

## Consequences

- The chart gives the host to the API (`API_URL`) and to the pages (`STATIC_SERVER_VAR_API_URL`). The `Content-Security-Policy` of the pages names it in `connect-src` and `img-src`.
- The API host must be on the same site as the pages, because the pictures carry `Cross-Origin-Resource-Policy: same-site`.
- The contact form causes a preflight request, which the browser caches for at most two hours.
