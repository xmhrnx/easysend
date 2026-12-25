# EasySend

Send files, folders and text between any devices — nearby, across the internet, or to
someone who doesn't have the app. Built in Go with [Giode](https://github.com/xmhrnx/giode)
for Windows, macOS, Linux, Android and iOS.

**Get it:** [Microsoft Store](https://apps.microsoft.com/detail/9NRD1RDP4J3C) ·
[GitHub releases](https://github.com/xmhrnx/easysend/releases/latest) (Windows, macOS, Linux, Android) ·
[website](https://xmhrnx.github.io/easysend/)

![EasySend](docs/screenshots/send.png)

## Three ways to send

| | How it works | Talks to |
| --- | --- | --- |
| **Nearby** | Devices on the same network find each other automatically (multicast + subnet scan, or add by IP). Transfers go directly over HTTPS. | Other EasySend devices **and the LocalSend apps** (LocalSend protocol v2) |
| **Internet** | Choose **People who have EasySend** for an encrypted Magic Wormhole code or **Anyone with a browser** for an Anywhere link. | EasySend, compatible Magic Wormhole clients, or a browser |
| **Link & QR** | Share a browser download link or QR code with an optional expiry, download limit and PIN. Choose **Same Wi-Fi** for local downloads or **Anywhere** for other networks. | Any browser |

Receiving works the same way in reverse: accept nearby requests (or auto-accept from
favorites), type a wormhole code, or turn on **Receive from a browser** and let people
scan a QR code to upload files and messages from their phone's browser.

## Features

- Drag and drop, folders (structure kept), text notes and clipboard text
- Accept/decline dialog, favorites, auto-accept, receive PIN
- Live progress with speed and time left; cancel anytime; full history
- "Show in folder" for received files; one-tap copy for received text
- Tray icon with quick actions, minimize/close to tray, **start at login** (opens quietly
  in the tray), always-start-hidden option
- "Share → EasySend" from any app on Android and iOS; "Send with EasySend" in the desktop file manager's right-click menu; files opened with the app
  are added to the selection; single instance
- System notifications; keeps transfers alive in the background on phones
- Dark, outline-only design: neutral dark surfaces with gold only for lines, text and icons (plus light and system modes) and five metallic accents (gold, rose gold, amber, champagne, bronze); adaptive layout (sidebar on desktop,
  tab bar on phones)
- Separate profiles with `EASYSEND_PROFILE=name` (run several copies side by side)

## Build and run

Needs Go 1.26+ and the [Giode CLI](https://github.com/xmhrnx/giode/tree/main/cli):

```bash
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.22-alpha.1
```

```bash
giode run                    # run on this computer
```

```bash
giode build linux windows    # dist/linux, dist/windows
```

```bash
giode build android          # needs the Android SDK/NDK (giode doctor)
```

```bash
giode build macos dmg ios    # on a Mac with Xcode
```

Use the Giode CLI to build and test so the compiler includes the `.gox` files.
Generated Go files are temporary. Keep one UI component per GOX file and
group related components in a folder, such as `ui/internal/send/device/`.
Put settings and event handlers on the opening tag. GOX rejects method
chains after a tag. Use tags for custom components too, like
`<design.Chip theme="theme.primary">{design.Tr("Peer-to-peer")}</design.Chip>`.
Keep stateful controls on the owning screen so redraws preserve their state.

```bash
giode fmt -check ui
giode test ./...
```

## Layout

```
main.go              wiring: window, tray, single instance, services
internal/item        what gets sent; safe paths for received names
internal/localsend   LocalSend v2: discovery, HTTPS server, client
internal/wormhole    Magic Wormhole send/receive (files, folders, text)
internal/webshare    browser download/upload pages, PIN, expiry
internal/natmap      UPnP IGD port mapping for public browser links
internal/transfer    transfer tracking and history
internal/settings    preferences
internal/memtrim     returns memory to the system when the app goes quiet
internal/engine      runs the services, exposes state to the UI
ui/                  GOX app shell and platform integration
ui/internal/         screens, navigation, dialogs and shared components
assets/              icon (SVG sources + PNGs), Android icon layers, Inter font
```

## Security notes

- Nearby transfers use HTTPS with a per-device self-signed certificate, as LocalSend does.
- **Internet → People who have EasySend** uses Magic Wormhole codes and end-to-end encryption.
- **Internet → Anyone with a browser** uses the same **Anywhere** link and
  access settings as **Link & QR**.
- **Same Wi-Fi** links use plain HTTP. A PIN restricts access but does not encrypt traffic.
- **Anywhere** links use `https://easysend-relay.giode.dev` to serve the download page
  and secure WebSockets to connect the browser to the sender. Files travel directly
  over encrypted WebRTC.

## Known limits

- **Anywhere** downloads need a direct WebRTC connection. If the network blocks it,
  use an Internet code instead.
- iOS device builds need App IDs for the app and its share extension, the App Group
  `group.app.easysend` on both, and the extension's profile in `ios.share_profile`.
- The tray needs a status-notifier host on Linux (KDE; GNOME with the AppIndicator
  extension). On Wayland, hiding the window and close-to-tray aren't available.

Inter is © The Inter Project Authors, under the SIL Open Font License (assets/fonts).

## Help & support

Settings has a **Help & support** card (and the desktop tray menu has the same entries),
built on Giode's `support` package. The settings live in `ui/support.go`.

- **Report a problem** opens a form whose reports become issues in xmhrnx/easysend,
  through Giode's support relay at `https://support.giode.dev/report` (a
  Cloudflare Worker, `support/relay` in the Giode repository, with `"easysend"` mapped to
  `"xmhrnx/easysend"` in its `APPS`), so users need no GitHub account. The address is
  `reportURL` in `ui/support.go`. Reports can include the last crash, which `crash.Init`
  in `main.go` records.
- **Donate** opens <https://ko-fi.com/xmhrnx> on direct downloads, Linux and the
  Microsoft Store. Where the store requires its own payments (iOS, the Mac App Store,
  Google Play) it offers tips as in-app purchases instead: create **consumable** products
  `tip_coffee`, `tip_lunch` and `tip_dinner` in App Store Connect and the Play Console.

## Releases

Publishing a GitHub release starts the [release workflow](.github/workflows/release.yml).
It builds and attaches the Linux, Windows, Android, macOS and iOS packages
using the configured signing secrets. See [Releasing EasySend](RELEASING.md)
for signing requirements and artifact recovery.

Pushes start no workflows. Run **Actions → Build website** to download the assembled site as a workflow artifact.

## Privacy

See [PRIVACY.md](PRIVACY.md): no accounts, no ads, no analytics; files go device to device.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
