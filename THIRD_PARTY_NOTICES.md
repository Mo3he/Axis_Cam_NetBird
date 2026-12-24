# Third-party notices

This package contains the NetBird embedded client and its dependencies. The
packaging code in this repository is licensed under the BSD 3-Clause License;
upstream components retain their own licenses.

## NetBird

- Project: <https://github.com/netbirdio/netbird>
- License: BSD 3-Clause for the client components used here.
- Version: pinned by the `github.com/netbirdio/netbird` require directive in
  `go.mod`, which is rewritten automatically on every upstream bump. It is not
  repeated here, so that this file cannot state a version the binary does not
  contain.
- Changed at build: one line of `client/system/osrelease_unix.go`, so that the
  system is reported as `AXIS OS` without the text in brackets (see `Dockerfile`).

## WireGuard userspace implementation

- Project: <https://github.com/netbirdio/wireguard-go>
- License: MIT.
- Used through NetBird's userspace WireGuard and netstack implementation.

## gVisor netstack

- Project: <https://gvisor.dev/>
- License: Apache License 2.0.

## Go dependencies

- **github.com/things-go/go-socks5** — MIT license —
  <https://github.com/things-go/go-socks5>.
- **Pion STUN** — MIT license — <https://github.com/pion/stun>.
  A temporary <https://github.com/Mo3he/stun> compatibility fork backports
  upstream commit `cfe8f95bcae610be653f084e6e81743ed1bf4176` and its
  regression test for GO-2026-6163 onto the transport/v3 API that NetBird
  0.85.1 supports. The replacement is pinned to a commit in `go.mod`;
  remove it when NetBird supports the fixed upstream STUN API.

The complete dependency and license metadata is recorded in `go.mod` and
`go.sum`. This package is built with `CGO_ENABLED=0`; it does not link against
system libraries for the Go daemon.

## Trademarks

NetBird and WireGuard are trademarks of their respective owners. This is an
independent community project and is not affiliated with or endorsed by NetBird,
WireGuard, or Axis Communications.
