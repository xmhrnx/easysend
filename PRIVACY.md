# EasySend privacy policy

_Effective 14 December 2026_

EasySend sends files, folders and text between your devices and to other people. It is
built to keep what you send between you and the people you send it to. It has no
accounts, no advertising, no analytics and no tracking, and the developer never receives
the files or text you transfer.

This policy explains what EasySend does with data, on every platform it runs on
(Windows, macOS, Linux, Android and iOS).

## App updates

The app checks GitHub for releases. GitHub receives your IP address and the name of the project. You can turn off automatic checks in Settings. For direct installs, choose Download update to fetch the verified package, then Install update to install it. Store copies only check for updates.

## What stays on your device

- **Your settings and transfer history**: device name, preferences, favorite devices and the list of past
  transfers are stored only on your device, in EasySend's own data folder.
- **Files you receive** are saved on your device: in your Downloads folder (EasySend's
  folder in the app's Documents on iPhone and iPad), or a folder you choose.
- **Crash information**: if EasySend crashes, a description of the crash is saved on
  your device. It is sent only if you choose to attach it to a problem report.
- **A short networking log** (which network adapters and ports EasySend uses, which
  devices it found) is kept in memory while the app runs and is sent only if you choose
  to attach it to a problem report.

## Sending to nearby devices

When EasySend is visible to nearby devices, it announces itself on your local network,
as the LocalSend protocol does: your device name, device type and model, an identifier
for your device, and the port it listens on. Other devices on the same network running
EasySend or LocalSend can see this. You can turn this off in Settings → Network →
Visible to nearby devices.

Files and text go directly from one device to the other over your local network,
encrypted with HTTPS. They don't pass through any server.

## Syncing folders

You choose a folder and invite a device on your local network. The invitation includes
your device name and the folder name. The recipient must accept the invitation, even
if they automatically accept ordinary transfers. EasySend uses device certificates
to verify that each device has permission to sync that folder.

While EasySend is running, paired devices exchange files and a folder index directly
over HTTPS. Folder sync uses neither Cloudflare nor the Magic Wormhole servers.
Each device keeps a local copy of the index, including relative file paths, sizes,
modification times, content hashes, records of deletions and the device ID associated
with each change. Each device also stores the folder's local path, the names,
certificate fingerprints and last known network addresses of paired devices, and a
record of which file versions they last shared.

**Changes and deletions sync automatically.** A file added later can be shared without
another prompt. Deleting a file can remove it from the other devices. If two devices
edit a file independently, EasySend keeps the later edit under the original name and
syncs the other version as a conflict copy. If an edit conflicts with a deletion,
EasySend keeps the edited file.

You can disconnect one device or choose **Stop syncing** for the entire folder.
Stopping sync for the folder removes its sync settings and index from this device.
Files already copied stay on each device. Other devices can continue syncing with
each other.

## Sending over the internet with a code

Internet transfers use the Magic Wormhole protocol. The two devices meet through a
rendezvous server and, when they can't connect directly, a relay server. By default
these are the public servers run by the Magic Wormhole project
(`relay.magic-wormhole.io` and `transit.magic-wormhole.io`). You can choose your own in
Settings → Internet transfers.

Everything you send is end-to-end encrypted with a key derived from the code, so these
servers can't read it. Like any server, they can see your IP address, when you connect
and how much data is transferred.

## Sharing with a link or QR code

When you select items in **Link & QR**, EasySend creates a browser link automatically.
Anyone with the link and any required PIN can download the shared items until you stop
sharing, the link expires or the download limit is reached. Switching tabs leaves the
link active. Choose **Stop sharing** to revoke it.

**Same Wi-Fi** links open directly on your device over plain HTTP. Someone who can
observe traffic on that network could see the files and PIN. A PIN controls access
but does not encrypt the connection. For sensitive transfers, use an Internet code
or an Anywhere link.

**The relay connection starts automatically**, even when Same Wi-Fi is selected.
To make an Anywhere link available, EasySend connects over a secure WebSocket (WSS)
to a Cloudflare Worker run by the developer at `easysend-relay.giode.dev`.
EasySend generates a random device ID and secret, saves them on your device and
sends them to the relay over WSS.
The relay stores a hash of the secret against the ID to recognize your device on
later connections. A link can expire while the relay connection stays open.
EasySend disconnects when you remove the last browser share or quit the app.

**Anywhere** links work across networks. The relay serves the download page over
HTTPS. The browser and EasySend exchange connection details through the relay over
WSS. Both may contact Cloudflare's and Google's STUN servers to learn their public
network addresses. Cloudflare can see the IP addresses, the requested URL (including
the device ID and share token) and the connection details. The browser sends any PIN
directly to your device over an encrypted WebRTC connection. The shared files travel
over that same direct connection and never pass through the relay or Cloudflare.

When "Receive from a browser" is on, anyone with its link can upload files and text to
your device.

When "Open browser links to the internet" is on, EasySend asks your router (with UPnP)
to forward a port to your device so links work from outside your network. Your router
then accepts connections on that port from the internet.

## Reporting a problem

If you use Report a problem, EasySend sends your report to
`https://support.giode.dev/report`. The developer runs this service on Cloudflare.
It posts the report as an issue in EasySend's **public** GitHub repository
(github.com/xmhrnx/easysend). A report contains:

- the summary and details you type;
- if you leave them ticked: the app version and build, your operating system and its
  version, processor type, device model and language;
- if you tick them: the last crash, and the networking log (network adapter names, the
  local IP addresses of your device, ports, and the names and local addresses of
  devices EasySend found or that connected to it).

The form shows what will be sent before you send it. Don't include anything you don't
want to be public.

If you leave an email address so the developer can reply, it is **not** published: it
is stored privately on the relay for one year, then deleted. To limit abuse, the relay
counts reports from each IP address; these counts are deleted after about a day.

Cloudflare's and GitHub's privacy policies also apply to reports.

## Donations and tips

On Windows, Linux and Macs not installed from the App Store, the Donate button opens the
developer's page on Ko-fi in your browser; Ko-fi's privacy policy applies there.

In apps installed from the App Store or Google Play, tips are in-app purchases processed
by Apple or Google. The developer receives no payment details; Apple's and Google's
privacy policies apply. Tips unlock nothing in the app.

## Permissions

EasySend asks only for what it uses:

- **Local network** access, to find nearby devices, transfer files and sync folders.
- **Notifications**, to tell you when something arrives (optional).
- **Files** access covers the items you send, where you save received files and the
  folders you choose to sync. EasySend can read, create, update and delete files in
  synced folders.
- On desktops, **start at login**, only if you turn it on.

## Children

EasySend doesn't collect personal information from anyone, including children.

## Changes

If this policy changes, the new version will be published here with a new effective
date.

## Contact

Questions about privacy: use Report a problem in the app, or open an issue at
https://github.com/xmhrnx/easysend/issues.
