# Changelog

## Unreleased

- A setting changed at the moment when the app looked through its settings, which it
  did every 30 seconds, could take 20 seconds or more to save, and the app stood still
  that long. The app no longer looks on a timer: the camera tells it about each change.

## 0.86.1 - 2026-12-28

- Update to upstream 0.86.1.

## 0.86.0 - 2026-12-24

- Update to upstream 0.86.0.
- NetBird's dashboard now shows the NetBird version the app runs, for example `0.85.2`,
  instead of `development`, and the system as `AXIS OS 12.11.187` instead of a long
  text that was cut off. NetBird's own updater stays off.

## 0.85.2-1 - 2026-12-24

- Changes to the app; still upstream 0.85.2.
- Stopping the VPN process now signals its whole process group (the child is started with setpgid, the bridge uses kill(-pid)), so helper processes are not left running after a stop or restart, as in the OpenVPN and OpenConnect apps.
- The config file with the setup key is now created owner-only (0600) from the start, instead of being tightened after it is written. A file left by an older build is tightened on the next write.
- A setting changed through the camera's own API (`param.cgi`) in the moment the
  app starts is now used about 5 seconds later. Before, the app could miss it
  and work with the old value until its next restart.
- A stop that comes while the app is still starting is no longer lost. Before, AXIS OS
  could wait up to 90 seconds and then kill the app, which held up an update.
- The page asks again for the settings when the app does not answer yet, right after a
  start. Before, on a device without `param.cgi` (a recorder), it could show the default settings.
- New look for the app's page, like Event Engine and the camera's own pages: a
  menu on the left (Connection, Settings, Log), the state of the VPN always at
  the top, and a layout for phones. An app that is not set up yet opens on
  Settings. All settings and functions are the same.
- The page tells when there is a newer version, with a link to it, and has a
  *Check for updates* button. The browser asks GitHub at most once a day.
- The menu can be reduced to its icons, with the button at the left of the header.
- After an update, the browser fetches the page's new style and script files by itself.
  Before, it could go on using the old ones, and the page looked wrong until a forced refresh.

## 0.85.2 - 2026-12-18

- Update to upstream 0.85.2.
- Renovate: hold STUN majors, STUN v3 (fork and upstream) below 3.1.2 and `golang.org/x/crypto` below 0.60.0 until NetBird upstream after v0.85.1 fixes the incompatibilities.

## 0.85.1 - 2026-12-12

- Update to upstream 0.85.1.
- Security: backport the upstream STUN panic fix (GO-2026-6163) through the
  `Mo3he/stun` compatibility fork; STUN 3.1.5's transport API does not
  compile with NetBird 0.85.1. Update `golang.org/x/net` to 0.64.0 and
  `pkg/sftp` to 1.13.13 for GO-2026-7051 (IDNA CPU exhaustion) and
  GO-2026-7077 (SFTP server data race).
- Keep `golang.org/x/crypto` at 0.59.0 through a module replacement:
  0.60.0 panics on NetBird 0.85.1's low-order-key sentinel initialization.
  NetBird's own low-order-key rejection remains in place.
- Build with Go 1.27.5 for GO-2026-7052 (CPU exhaustion in the standard
  library's HTTP/2 code).
- Add `PostQuantum` (`off`, `permissive` or `strict`, default `off`) to turn
  on NetBird's experimental post-quantum key exchange (ML-KEM, upstream 0.85).
  Permissive uses a post-quantum key with peers that support it and plain
  WireGuard with the others; strict blocks traffic to any peer until a
  post-quantum key is in place. A minimum mode set in the NetBird account
  applies on top. The status API reports the setting (`post_quantum`), the
  mode in effect (`post_quantum_mode`) and the number of connected peers on a
  post-quantum key (`post_quantum_peers`).

## 0.85.0 - 2026-12-08

- Update to upstream 0.85.0.
- Declared minimum AXIS OS (`compatibleOsVersions`) lowered from 12.10.68 to 11.11, the oldest AXIS OS the app is device-tested on. AXIS OS before 12.10 ignores the field; on 10.x the settings page cannot reach the app (reverse proxies need 11.8 or later).

## 0.84.1 - 2026-12-02

- Update to upstream 0.84.1.
- Security: update `pion/dtls/v3` to 3.1.16 (DTLS authentication bypass,
  peer impersonation and handshake resource exhaustion advisories) and
  `klauspost/compress` to 1.20.2 (panic on two-block frames). The
  `pion/dtls/v2` advisories have no fix yet; they go away when upstream's
  move to `pion/turn` v4 is released.

## 0.84.0 - 2026-11-28

- Settings can no longer hold a line break, whoever set it (settings page,
  API or `param.cgi`): the app removes it within 30 s. AXIS OS cannot read a
  line break back from a setting, so the next install or upgrade failed,
  AXIS OS removed the app, and installing it again could fail the same way.
- Update to upstream 0.84.0.

## 0.83.2 - 2026-11-21

- Update to upstream 0.83.2.

## 0.83.1 - 2026-11-14

- Update to upstream 0.83.1.

## 0.82.2 - 2026-11-13

- Update to upstream 0.82.1.
- Fix HTTPS over the overlay on AXIS OS 13. Its web server answers `127.0.0.1`
  in plain HTTP on every port, 443 included, so HTTPS to the camera over
  NetBird failed. Forwarded ports now connect to `[::1]`, which every AXIS OS
  version serves like the network (with TLS on 443), and fall back to
  `127.0.0.1` for services that listen only there (such as port 80 on an
  HTTPS-only device).
- The inbound SOCKS5 proxy only reaches ports on the camera, as documented. It
  used to connect to any address a peer asked for, including other devices on
  the camera's network and the internet, which bypassed NetBird's access
  policies for those resources. Use Routing mode to reach other devices on the
  camera's network. It now accepts only TCP CONNECT requests.
- The inbound SOCKS5 proxy no longer reaches services on the camera that
  listen only on `127.0.0.1`, such as apps' settings back ends, which have no
  login of their own. For services that listen only on IPv4 it falls back to
  `127.0.0.2`, so every service reachable from the camera's LAN stays
  reachable.

## 0.82.1 - 2026-11-10

- Update to upstream 0.82.1.
- Add routing peer support: the camera can serve NetBird Network Routes,
  Networks resources, and exit-node routes assigned to it in the dashboard
  (`RoutingMode`: `off`, `internet`, or `full`).
- Add `AcceptRoutes` so the outbound proxies can use routes and exit nodes from
  other peers.
- Show served routes, routes via peers, and the exit node in use on the
  settings page and in the status API.
- Both outbound proxies now resolve host names through NetBird DNS first, so
  the SOCKS5 proxy reaches NetBird peer names. With `AcceptRoutes`, names
  NetBird DNS cannot resolve fall back to the camera's system DNS, so public
  names work through an exit node on accounts without a nameserver group.
- Time out proxy connections that no peer can carry after 30 seconds instead
  of waiting for TCP to give up.
- Require an `X-NetBird-Action` header on settings changes through
  `/local/NetBird_VPN/config/settings`, so other websites cannot change the
  settings through an administrator's browser session.
- Document using the outbound proxies from other camera apps.

## 0.82.0 - 2026-10-30

- Update to upstream 0.82.0.

## 0.81.5 - 2026-10-27

- Update to upstream 0.81.5.

## 0.81.4 - 2026-10-26

- Update to upstream 0.81.4.
- Rebuilt with Go 1.27.3 and newer golang.org/x/net and golang.org/x/crypto,
  fixing reachable vulnerabilities (GO-2026-6809, GO-2026-6603, GO-2026-6610,
  GO-2026-6611, GO-2026-6612, GO-2026-6617, GO-2026-6354, GO-2026-6355).

## 0.81.3 - 2026-10-20

- Update to upstream 0.81.3.

## 0.81.2 - 2026-10-17

- Update to upstream 0.81.2.

## 0.81.1 - 2026-10-16

- Update to upstream 0.81.1.

## 0.80.0 - 2026-10-02

- Update to upstream 0.80.0.

## 0.79.0 - 2026-09-19

- Update to upstream 0.79.0.

## 0.78.2 - 2026-09-15

- Update to upstream 0.78.2.

## 0.78.1 - 2026-09-04

- Update to upstream 0.78.1.

## 0.77.1 - 2026-08-22

- Update to upstream 0.77.1.

## 0.77.0

- Fixed settings not loading or saving on devices without `/axis-cgi/param.cgi`,
  such as recorder/NVR- and access-control-class devices.
- Added a settings endpoint at `/local/NetBird_VPN/config/settings` that the
  settings page falls back to when `param.cgi` is unavailable. It is served by
  the parameter bridge so the setup key can be entered before enrollment.
- Fixed the settings page showing a raw `Unexpected token '<'` JSON error before
  a setup key is entered. It now reports `Not running` and prompts for a key.
- Updated the embedded NetBird client to v0.77.0.
- Aligned the package version with the bundled NetBird release so new upstream
  releases are built and published automatically.
- Added inbound port forwarding so the camera is reachable on its NetBird IP,
  with a configurable `ForwardPorts` list defaulting to `80,443,554`.
- Added an inbound SOCKS5 proxy on the NetBird IP, port `1080` by default, for
  reaching any camera port from the overlay.

## 0.1.2

- Added a configurable loopback SOCKS5 proxy, default `127.0.0.1:11080`, with a
  new `Socks5Port` parameter.
- Added SOCKS5 reporting to the settings page and the status API.
- Added a light/dark theme toggle that persists across sessions.
- Added a live service log viewer with severity highlighting and scroll control.
- Added a connection banner showing connected, connecting, or stopped state.
- Cleared the stored setup key automatically after successful enrollment.
- Reused the persisted NetBird identity on restart so the client reconnects once
  the setup key has been cleared.

## 0.1.1

- Added the ACAP settings and connection-status page.
- Added a status endpoint reporting management, Signal, and overlay state.
- Added aarch64 and armv7hf package builds and CI packaging.
- Changed the default loopback HTTP proxy port to `18080` to avoid common ACAP
  port collisions.
- Added a LAN-only self-hosted NetBird server configuration for testing.

## 0.1.0

- Initial userspace NetBird ACAP prototype.
- Verified on AXIS OS 13 aarch64 hardware.
- Uses NetBird embedded client netstack mode without root, `/dev/net/tun`, or kernel WireGuard.
