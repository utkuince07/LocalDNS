<p align="center">
  <a href="https://localdns.vercel.app/?lang=en"><img src="docs/screenshots/banner-en.png" width="100%" alt="LocalDNS: open Discord and blocked sites without a VPN"></a>
</p>

<h1 align="center">LocalDNS</h1>

<p align="center">
  A small app that opens Discord and blocked websites in Turkey <b>without a VPN</b>.<br>
  Windows · Android · Linux · macOS. No account, no server: everything runs on your own device.
</p>

<p align="center">
  <a href="../../releases/latest"><b>⬇ Download</b></a> ·
  <a href="https://localdns.vercel.app/">Website</a> ·
  <a href="https://localdns.vercel.app/?lang=en#video">Promo video</a> ·
  <a href="#features">Features</a> ·
  <a href="#install">Install</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#faq">FAQ</a> ·
  <a href="README.md">Türkçe</a>
</p>

<table align="center">
  <tr>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/en-home.png" width="300" alt="LocalDNS home screen in English: connected, with Discord, blocked sites and secure DNS listed"><br>
      <b>Connected</b>
    </td>
    <td align="center" valign="bottom">
      <img src="docs/screenshots/en-settings.png" width="300" alt="LocalDNS settings in English: ad blocker, malicious site protection and site test"><br>
      <b>Settings</b>
    </td>
  </tr>
</table>

<p align="center"><sub>The app speaks 16 languages and follows your system language; it can be changed in Settings › Appearance.</sub></p>

## Why

Turkish internet providers block Discord and many websites in two ways: their DNS servers return a fake address for
blocked names, and their filters read the site name (SNI) in the first packet of an HTTPS connection and cut it.
A VPN gets around both, but it sends all your traffic through someone else's server and slows down games and voice.

LocalDNS works around both blocks **on your device** instead: names are looked up over encrypted DNS, and the first
packet is split so the filter can't read the name. Traffic still goes straight to the site; nothing passes through a
third-party server.

## Download

| | File | Requires |
|---|---|---|
| 🖥️ **Windows** | Installer: [`LocalDNS-Setup.exe`](../../releases/latest/download/LocalDNS-Setup.exe) · ARM64 (Snapdragon): [`LocalDNS-Setup-arm64.exe`](../../releases/latest/download/LocalDNS-Setup-arm64.exe) | Windows 10 / 11, 64-bit |
| 📱 **Android** | [`LocalDNS.apk`](../../releases/latest/download/LocalDNS.apk) | Android 7.0+ (phone, tablet, Android TV) |
| 🐧 **Linux** | [`LocalDNS-linux.run`](../../releases/latest/download/LocalDNS-linux.run) (one file: x86_64 and ARM64) | 64-bit, `sudo` |
| 🍎 **macOS** | [`LocalDNS-macos.tar.gz`](../../releases/latest/download/LocalDNS-macos.tar.gz) (one file: Apple Silicon and Intel) | macOS 11+, `sudo` |

Homebrew (macOS, Linux): `brew tap utkuince07/localdns https://github.com/utkuince07/LocalDNS && brew install localdns`.
Every file is built from this repository by GitHub Actions; check it against `SHA256SUMS.txt` in the release. Each file also has a
build provenance attestation signed by GitHub and a dependency list (`LocalDNS-sbom.spdx.json`): `gh attestation verify LocalDNS-Setup.exe --repo utkuince07/LocalDNS`.
Older versions: [Releases](../../releases).

## Features

| | |
|---|---|
| ⚡ **One button**<br>Discord (voice included) and blocked sites open together; no modes to pick. | 🔒 **Encrypted DNS**<br>Names are resolved over DoH: Cloudflare, Google, Quad9, AdGuard or your own address. |
| ✂️ **Split connection**<br>The first HTTPS packet is split so the filter can't read the name. The method that works is remembered per site. | 🎧 **Voice goes direct**<br>Voice and game packets are never touched and no driver is installed; latency shows on the home screen. |
| 🛡️ **Ad and malicious site blocking**<br>Optional; works in browsers and apps, with one-tap allow for a site that breaks. | 🩺 **Discord troubleshooter**<br>"Discord not loading?" tests the addresses and the voice server, and usually fixes what it finds with one button. |
| 🔄 **In-app updates**<br>A new version is verified and installed from inside the app; nothing is downloaded on its own. | 📺 **Android TV and selected apps**<br>The same APK runs on TV with the remote. On Android you can limit LocalDNS to the apps you pick. |
| 🔓 **Administrator permission is optional**<br>Say no on Windows and it runs in normal mode: browsers and Discord still open. | 🪶 **Light**<br>About 55–60 MB of memory in the background on Windows; every setting is restored when you disconnect. |

<details><summary><b>All features</b></summary>

- **Fallback DNS paths:** if DoH is blocked it moves to DNS-over-TLS (853), IPv6 and other providers, and retries DoH
  every few minutes. If no encrypted DNS answers at all, it falls back to your provider's DNS **as a last resort** so the
  internet keeps working, and says so with a warning (blocked sites won't open meanwhile); it switches back by itself.
- **Block detection:** your provider's DNS and encrypted DNS are compared; blocked sites are sent through the tunnel
  automatically. Sites with clean DNS that are cut by name (SNI), such as video servers, are learned and split from the start.
- **Remembers methods per network:** working methods and SNI blocks are stored on the device (`ogrenilen.json`), so sites
  open on the first try after a restart. Each network (home Wi‑Fi, mobile data, work) is kept apart. Anything unused for
  a week is forgotten; **Repair** resets it.
- **Full speed on unblocked sites:** sites that aren't blocked skip the tunnel and go straight to the nearest server.
- **Site test:** tells you whether a site is blocked at DNS, by name or by IP address, and shows a one-button fix when there is one (connect, fastest DNS server, retry all methods, the browser's secure DNS setting).
- **DNS speed test:** response time of each server; **Pick automatically** uses the two fastest each time you connect.
- **Start with the computer / connect on launch** (both off by default), **connection alerts** and automatic reconnect.
- **Windows:** system tray, optional **Ctrl+Alt+D** shortcut, ARM64 build.
- **Linux / macOS:** tray / menu bar icon (connect / disconnect, open the interface, quit).
- **Android:** quick settings tile (added in one tap from Settings on Android 13+), home screen widget, live notification,
  **connect by network** (Wi‑Fi only / mobile data only), Always-on VPN, **Selected apps**, works with Private DNS on.
- **Issue report:** one button opens a GitHub issue or copies the report; the sites you visit are never included.
- **Move your settings:** export to a file; every platform reads the same file.
- **Interface:** dark / light theme, accent colors with a free color picker, taskbar icon color (Windows), Mica on Windows 11, Material You on Android 12+, searchable settings,
  filterable log timeline, live speed graph, what's-new screen after updates. Animations are plain CSS; no extra libraries.
- **Transparency:** every place the app connects to is listed [on the website](https://localdns.vercel.app/#seffaflik). No telemetry.
- **Everything is undone when you disconnect.**

</details>

## Install

| | Steps |
|---|---|
| 🖥️ **Windows** | Open `LocalDNS-Setup.exe`, say **Yes** to the administrator prompt and confirm the install → press the power button → fully quit and reopen Discord and your browser. |
| 📱 **Android** | Open the APK and install it → tap the button and accept the **VPN prompt** → swipe Discord away from recent apps and open it again. |
| 🐧🍎 **Linux / macOS** | `curl -fsSL https://raw.githubusercontent.com/utkuince07/LocalDNS/main/install.sh \| sh` → `sudo localdns` → the interface opens in your browser. |

> Android calls this permission "VPN", but no traffic leaves your phone for a server: it is a local redirect running on the device.

> **Windows SmartScreen:** until the code-signing certificate is in place, Windows may say "Windows protected your PC".
> Click **More info › Run anyway**. You can check the file against `SHA256SUMS.txt` first.

<details><summary><b>Windows details</b></summary>

- **Installer:** copies the app to `Program Files\LocalDNS`, adds it to the Start menu and to **Settings › Apps**, where
  it can be removed (DNS / proxy settings are restored and LocalDNS folders are deleted).
- Closing the window minimizes LocalDNS to the **system tray** and keeps the connection. To quit completely: right-click the tray icon › **Quit**.
- Settings › **Startup and alerts**: **Start with Windows** (in the tray, no window) and **Connect on launch**; both off by default.
- **Updates:** the light in the top right turns orange when a new version is out. Settings › Updates › **Install this
  version** downloads it from GitHub, verifies it, installs it and restarts.
- If the internet breaks, use Settings › **Repair DNS**.

</details>

<details><summary><b>Android details</b></summary>

- While connected all apps go through LocalDNS; **Selected apps** limits it to a few (others, such as banking apps, aren't touched at all).
- Turn it on and off with the **LocalDNS** quick settings tile or the home screen **widget**.
- **Always-on VPN** is supported; if the connection drops you get a notification and it reconnects by itself.
- **Battery friendly:** with the screen off the notification isn't updated, nothing is measured and the connection
  check sends no extra queries; idle connections don't wake the radio. The phone isn't woken up for nothing.
- Works with the phone's **Private DNS** setting on; in that case the ad blocker and malicious site protection are off.
- **Android TV:** install the APK with a file manager; it shows up in the TV launcher and works with the remote's arrow keys.

</details>

<details><summary><b>Linux and macOS details</b></summary>

- The script downloads the latest release, checks its SHA-256 and installs it as `/usr/local/bin/localdns`.
- **One file:** on Linux, `LocalDNS-linux.run` works like a Windows .exe: download it and type `sudo sh LocalDNS-linux.run` in its folder
  (any distribution; it carries the x86_64 and ARM64 programs and runs the one for your CPU). On macOS the program in
  `LocalDNS-macos.tar.gz` runs on Apple Silicon and Intel: `tar xzf LocalDNS-macos.tar.gz && cd LocalDNS && sudo ./localdns`.
  Run the same command again to reopen the interface. On Linux a **LocalDNS** entry also appears in the applications menu after
  the first start (it asks for the admin password); remove it with `sudo localdns -remove-menu`.
- Moving from 2.0.44 or earlier: the Linux and macOS file names changed (there used to be one file per CPU, plus .deb / .rpm), so the
  old version can't update itself; download the new file once by hand. If you installed the .deb / .rpm, first run
  `sudo apt remove localdns` / `sudo dnf remove localdns`.
- **Tray / menu bar icon:** shown next to the clock while LocalDNS runs: connect / disconnect, open the interface, quit. On Linux it
  appears directly in KDE, Cinnamon, XFCE, MATE and Budgie, and in GNOME with the AppIndicator extension. To hide it: `sudo localdns -no-tray`.
- **Linux:** with systemd-resolved a temporary setting is written under `/run`; otherwise `/etc/resolv.conf` is backed up and changed.
- **macOS:** the DNS of active network services (Wi‑Fi, Ethernet) is set to 127.0.0.1. If you downloaded with a browser,
  run `xattr -dr com.apple.quarantine .` once in the folder (not needed with the script or Homebrew).
- The old setting comes back when you disconnect; after an unexpected exit run `sudo localdns -restore`.

</details>

## How it works

```
Discord / browser ──► LocalDNS (on your device)
                       ├─ DNS lookup ─────► encrypted DNS (server you pick) → gets around DNS blocks
                       ├─ HTTPS connection ► first packet sent in pieces    → the SNI filter can't read the name
                       └─ voice (UDP) ─────► direct                         → voice packets are never touched
```

<p align="center">
  <a href="https://localdns.vercel.app/"><img src="docs/screenshots/site-en.png" width="860" alt="LocalDNS website: blue opening area, download buttons and an app window you can try; phone view on the right"></a><br>
  <sub>Website: <a href="https://localdns.vercel.app/">localdns.vercel.app</a>. Downloads, an app window you can try, an animation of how the block is passed, and site search (Ctrl+K). Phone friendly, Türkçe / English, light and dark theme.</sub>
</p>

**What it is built with**

| Part | Language / tool |
|---|---|
| Engine (DNS, unblocking) | Go; the same code on every device |
| Windows window and tray | Rust + [Tauri](https://tauri.app); the interface is drawn by Windows' WebView2 |
| Interface | HTML, CSS, JavaScript (`ui.html`; in the browser on Linux and macOS) |
| Android | Java + the same Go engine ([gVisor](https://gvisor.dev) network stack) |
| Website | React + Vite |

On Windows it uses about 55–60 MB of memory in the background (the engine alone 7–12 MB); this is measured on a real
Windows machine on GitHub after every change.

<details><summary><b>Technical details</b></summary>

- **Windows:** a single NRPT rule (`.`) sends every DNS query to LocalDNS. Discord addresses reach a local listener on
  port 443 and go on to the real server split into pieces. Every other name is asked of both encrypted DNS and your
  provider's DNS; if the provider can't find it or returns a different (block page) address, the name counts as blocked
  and is opened split through the local listener. Browsers also get a proxy script (PAC). The DNS rule and the proxy
  setting are written straight to Windows (no PowerShell), and every connect checks that the rule really works.
  A CI job connects and disconnects on a real Windows machine on every commit and checks that nothing is left behind;
  on Android, an emulator connects through the quick settings tile, reaches Discord and websites, and checks the VPN closes on disconnect.
- **Unblocked sites stay fast:** when the addresses differ, LocalDNS checks whether the provider's server presents a valid
  TLS certificate for that site; if it does, the site isn't treated as blocked and the nearby server is used.
- **Split methods:** TLS record splitting, TCP splitting, out-of-order (TTL), byte-by-byte SNI splitting and "urgent data"
  (TCP OOB). They are tried in a staggered race; the first to answer wins and is remembered for that site. For plain
  `http://` requests the `Host` header is hidden and split.
- **Android:** `VpnService` opens a local interface; packets go to the same Go engine through the [gVisor](https://gvisor.dev)
  network stack (DNS, split methods and block detection are the same code as on Windows). QUIC traffic of unblocked sites passes directly.

</details>

## FAQ

<details><summary><b>Discord won't open, or voice is stuck on "RTC Connecting"</b></summary>

Press **Discord not loading?** on the home screen: the troubleshooter tells you where the problem is and usually fixes it with one button (connects,
restarts Discord, picks the fastest DNS server, retries all methods or shows the browser's secure DNS settings
page; on a phone it opens the network settings or Discord's app page). Usually quitting
Discord completely (from the tray too) and reopening it is enough. Turning off "Quality of Service High Packet Priority"
in Discord also helps. On Android, Settings › Network › **Private DNS** should be "Off" or "Automatic".
</details>

<details><summary><b>Does it slow my computer down? How much memory does it use?</b></summary>

It's light. On Windows, while connected with the window closed (waiting in the tray), it uses about **60 MB** of memory in
total, about 10 MB of which is the engine. With the window open the interface uses more; closing it shrinks it again. This is
measured automatically in CI on every change (`.github/workflows/ci.yml`, "Bellek ölçümü"). It doesn't touch games or voice.
</details>

<details><summary><b>I'm connected but a blocked site won't open</b></summary>

- Close the browser **completely** and reopen it (it shouldn't stay in the tray).
- Turn off the browser's own VPN (e.g. Opera VPN) or proxy extensions.
- Turn off the browser's **secure DNS / DNS-over-HTTPS** setting; while it's on, the browser doesn't ask LocalDNS. LocalDNS
  detects this in Chrome, Edge, Brave, Opera, Vivaldi, Yandex and Firefox and shows which browser and its settings page on the home screen.
- The **Browser** row on the home screen should say "Using the proxy".
- Type the address into **Site test** to see the kind of block. If it says the site can't be reached, the site is
  blocked by IP address; DNS or split connections can't get around that.
</details>

<details><summary><b>Does it change my computer's settings?</b></summary>

While connected a DNS rule is added and browsers get a proxy script; both are removed when you disconnect, quit, or
Windows shuts down. If the program crashes it cleans up on the next start. There is also a **Repair DNS** button.
</details>

<details><summary><b>Does my data go anywhere?</b></summary>

No. LocalDNS has no server, asks for no account and sends no statistics. Outside connections: the DNS server you pick
(Cloudflare by default), the update check on GitHub and, if you turn them on, weekly ad / malicious site list downloads.
Full list: [Transparency](https://localdns.vercel.app/#seffaflik).
</details>

<details><summary><b>Is the administrator permission safe?</b></summary>

It is used only to write Windows' DNS rules. No driver is installed and no other program is downloaded and run.
Details and how to report a vulnerability: [SECURITY.md](SECURITY.md).
</details>

<details><summary><b>Can I use it without administrator permission? (Normal mode)</b></summary>

Yes. If you say **No** when Windows asks at start, or turn on Settings › "Don't ask for administrator permission at
start", LocalDNS runs in **normal mode**: only the Windows proxy setting is used (no permission needed). Browsers and the
Discord app work; programs that ignore the proxy setting (some games and launchers) need **Full mode**. The
"Not using the proxy" row on the home screen shows which programs those are, and LocalDNS warns you if one lands on your
provider's block page. The **Switch to Full mode** button reopens LocalDNS as administrator. Installing and updating (which write to Program Files)
still ask for permission in normal mode.
</details>

<details><summary><b>Does it work outside Turkey?</b></summary>

It is built and tested against Turkish providers, but the same methods help with DNS and SNI blocking elsewhere. If it
works (or doesn't) on your provider, [tell us](../../issues/new?template=soru.yml).
</details>

Can't find an answer, or have an idea? [**Open a question**](../../issues/new?template=soru.yml); if something is broken,
[open a bug report](../../issues/new/choose). Issues in English are welcome.

## Development

<details><summary><b>Building from source and folders</b></summary>

You need [Go](https://go.dev) (version in `go.mod`); for the Tauri window, [Rust](https://rustup.rs) and Windows;
for Android also JDK 17+, `curl`, `unzip`, `zip`.

```bash
# On Windows: build the Tauri window and put it under uiapp/ to be embedded in the engine (optional)
(cd desktop && cargo build --release) && mkdir -p uiapp && cp desktop/target/release/LocalDNS-UI.exe uiapp/
./build.sh                # Windows: LocalDNS.exe (WIN_ARCH=arm64 for ARM64)
android/build.sh          # Android: LocalDNS.apk (downloads the Android tools the first time)
go build -o localdns .    # Linux / macOS: localdns (-dry leaves system settings alone)
go test ./...             # engine tests
go test -tags e2e -run E2E -v .   # Windows, as administrator: real connect / disconnect test
E2E_X86=1 android/build.sh && android/e2e.sh LocalDNS.apk   # Android emulator (adb): connect / disconnect test
cd web && npm ci && npm run dev   # website
cd web && npm run lint && npm test   # website: ESLint + Stylelint checks, unit tests (Vitest)
```

| Path | Contents |
|---|---|
| `*.go` | Engine: DNS (DoH + cache), DPI workarounds, block detection, Android network stack |
| `desktop/` | Windows window and system tray (Rust + Tauri); embedded in `LocalDNS.exe` |
| `ui.html` | Desktop interface (Windows window; in the browser on Linux / macOS) |
| `android/` | Android app (Java, no Gradle) |
| `web/` | Website (React + Vite), published at [localdns.vercel.app](https://localdns.vercel.app) |
| `packaging/` | Homebrew, winget, the Linux single file (`mkrun.go`), the macOS universal program (`fatmacho.go`), F-Droid, Microsoft Store and code signing notes |
| `docs/` | User notes (Turkish), screenshots |
| `scripts/screenshots/` | Regenerates the README screenshots and the Windows GIF from the app; Actions runs it after every release |

Code and comments are in Turkish; UI strings are translated in `i18n/`. Pull requests with new translations are welcome.

</details>

## Code signing policy

> **Status:** applied to SignPath Foundation. Until accepted, Windows binaries are published unsigned; this note will be
> removed with the first signed release.

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

- **What is signed:** only `LocalDNS.exe` (x64, ARM64) built by GitHub Actions from this repository, and its copy
  published as `LocalDNS-Setup.exe`. Nothing built locally or taken from elsewhere is signed. `SHA256SUMS.txt` is published
  with every release.
- **Team roles:** committers and reviewers: [@utkuince07](https://github.com/utkuince07); approvers:
  [@utkuince07](https://github.com/utkuince07). External contributions are reviewed before merging; every signing request
  is approved manually.
- **Privacy policy:** This program will not transfer any information to other networked systems unless specifically
  requested by the user or the person installing or operating it. To do its job it connects to: the chosen encrypted DNS
  server (name resolution), the internet provider's DNS (block detection; last-resort fallback with a warning when no
  encrypted DNS is reachable), the sites and Discord servers you open (directly), GitHub for update checks, and, only if
  enabled, ad / malicious-site list downloads. No telemetry, usage statistics or crash reports. Full list:
  [Transparency](https://localdns.vercel.app/#seffaflik) · [Privacy policy](https://localdns.vercel.app/gizlilik.html).

## Thanks

[SpoofDPI](https://github.com/xvzc/SpoofDPI) (SNI splitting and TTL methods, Apache-2.0) ·
[ByeDPI](https://github.com/hufrea/byedpi) ("urgent data" idea, MIT) ·
[Tauri](https://tauri.app) (window and tray) ·
[gVisor](https://gvisor.dev) (Android network stack) ·
[go-webview2](https://github.com/jchv/go-webview2) ·
[Hagezi DNS blocklists](https://github.com/hagezi/dns-blocklists) (GPL-3.0; not bundled, downloaded only when the feature is on)

## Disclaimer

LocalDNS is an open-source tool written for personal access to blocked services. Making sure your use complies with the
laws where you live is your responsibility. The software is provided "as is"; see [LICENSE](LICENSE). The Inter typeface in the interface is distributed under the SIL Open Font License 1.1; see [third_party/inter/OFL.txt](third_party/inter/OFL.txt).
