// The page a browser opens for an EasySend link from anywhere. It
// connects straight to the sending device (WebRTC): the relay only passes
// the connection details. Files stream to disk through the service worker
// (sw.js) where the browser allows, else they're saved from memory.

export const LOGO = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><linearGradient id="b" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#1B1B1E"/><stop offset="1" stop-color="#0A0A0B"/></linearGradient><radialGradient id="d" cx=".4" cy=".35" r=".75"><stop offset="0" stop-color="#EAD6A8"/><stop offset="1" stop-color="#B8975A"/></radialGradient></defs><rect width="64" height="64" rx="16" fill="url(#b)"/><g fill="none" stroke="#C8A96B"><circle cx="32" cy="32" r="10.5" stroke-width="1.6"/><circle cx="32" cy="32" r="17" stroke-width="1.3" stroke-opacity=".6"/><circle cx="32" cy="32" r="23.5" stroke-width="1" stroke-opacity=".32"/></g><circle cx="32" cy="32" r="5" fill="url(#d)"/></svg>`;

export function page() {
  return `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="color-scheme" content="dark light">
<meta name="robots" content="noindex">
<link rel="icon" href="data:image/svg+xml;base64,${btoa(LOGO)}">
<title>Download · EasySend</title>
<style>
:root{--bg:#0A0A0B;--panel:rgba(20,20,22,.9);--panel2:#18181B;--line:rgba(255,255,255,.08);--text:#EDEDEF;--muted:#8E8E96;--brand:#C8A96B;--brand2:#E0C894;--ok:#8CC08A;--bad:#E5735F;--orb:rgba(255,255,255,.04);--ring:rgba(200,169,107,.4)}
@media (prefers-color-scheme:light){:root{--bg:#F4F4F6;--panel:#FFFFFF;--panel2:#FFFFFF;--line:rgba(0,0,0,.09);--text:#18181B;--muted:#6B6B74;--brand:#A88A52;--orb:rgba(0,0,0,.035);--ring:rgba(168,138,82,.45)}}
*{box-sizing:border-box}html,body{margin:0}
body{min-height:100vh;background:var(--bg);color:var(--text);font:15px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,Inter,sans-serif;-webkit-font-smoothing:antialiased;padding:max(24px,env(safe-area-inset-top)) 16px 48px;overflow-x:hidden}
.wrap{max-width:720px;margin:0 auto}
header{display:flex;align-items:center;gap:12px;margin-bottom:28px}
header img{width:40px;height:40px;border-radius:12px}
header b{font-size:18px;letter-spacing:-.01em}header span{color:var(--muted);font-size:13px;display:block;margin-top:-2px}
.card{background:var(--panel);border:1px solid var(--line);border-radius:24px;padding:24px;box-shadow:none}
h1{font-size:28px;line-height:1.15;letter-spacing:-.02em;margin:0 0 6px}
.sub{color:var(--muted);margin:0 0 22px}
.btn{appearance:none;cursor:pointer;display:inline-flex;align-items:center;justify-content:center;gap:8px;height:48px;padding:0 22px;border-radius:14px;font:600 15px/1 inherit;color:var(--brand);background:transparent;border:1px solid var(--brand);text-decoration:none;transition:background .15s,transform .15s}
.btn:hover{background:var(--orb)}.btn:active{transform:translateY(1px)}
.btn.ghost{color:var(--text);border-color:var(--line)}
.btn.small{height:38px;padding:0 14px;border-radius:11px;font-size:14px}
.btn[disabled]{opacity:.5;pointer-events:none}
.list{display:flex;flex-direction:column;gap:10px;margin-top:20px}
.row{display:flex;align-items:center;gap:14px;padding:12px;border-radius:16px;background:var(--panel2);border:1px solid var(--line)}
.ico{flex:none;width:46px;height:46px;border-radius:13px;display:grid;place-items:center;border:1px solid var(--ring);color:var(--brand);overflow:hidden}
.ico img{width:100%;height:100%;object-fit:cover}
.meta{flex:1;min-width:0}.name{font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.size{color:var(--muted);font-size:13px}
.text{white-space:pre-wrap;word-break:break-word;font-size:14px;max-height:220px;overflow:auto;margin:6px 0 0;color:var(--text)}
.top{display:flex;gap:12px;flex-wrap:wrap;align-items:center;justify-content:space-between}
.pill{display:inline-flex;align-items:center;gap:6px;font-size:12px;color:var(--muted);padding:6px 10px;border-radius:99px;border:1px solid var(--line)}
.pill i{width:7px;height:7px;border-radius:50%;background:var(--ok)}
footer{text-align:center;color:var(--muted);font-size:12px;margin-top:28px}footer a{color:inherit}
input,textarea{width:100%;background:var(--panel2);color:var(--text);border:1px solid var(--line);border-radius:14px;padding:14px 16px;font:inherit;outline:none}
input:focus,textarea:focus{border-color:var(--brand);box-shadow:0 0 0 4px rgba(200,169,107,.18)}
.err{color:var(--bad);font-size:14px;margin:10px 0 0}
svg{display:block}
</style></head><body><div class="wrap">

<style>
.bar{height:4px;border-radius:2px;background:var(--line);margin-top:8px;overflow:hidden}.bar i{display:block;height:100%;width:0;background:var(--brand);transition:width .2s}
.state{text-align:center;padding:12px 0}.state h1{margin-bottom:8px}.spin{width:34px;height:34px;border-radius:50%;border:3px solid var(--line);border-top-color:var(--brand);margin:6px auto 18px;animation:s 1s linear infinite}@keyframes s{to{transform:rotate(360deg)}}
.hidden{display:none!important}
</style></head><body><div class="wrap">
<header><img src="data:image/svg+xml;base64,${btoa(LOGO)}" alt=""><div><b>EasySend</b><span id="from">Direct download</span></div></header>
<div class="card" id="card"><div class="state"><div class="spin"></div><h1>Connecting…</h1><p class="sub">Reaching the sender's device directly.</p></div></div>
<footer>Shared with <b>EasySend</b> — straight from the sender's device to yours. Nothing is stored anywhere in between.</footer>
</div>
<script>${script}</script></body></html>`;
}

const script = String.raw`
"use strict";
const parts = location.pathname.split("/");
const DEV = parts[2], TOKEN = parts[3];
const card = document.getElementById("card");
const CHUNK = 1 << 20, AHEAD = 4;
let pc, dc, ws, share = null, finished = false, onBytes = null, pin = "";

function el(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k === "class") e.className = v; else if (k.startsWith("on")) e.addEventListener(k.slice(2), v); else e.setAttribute(k, v);
  }
  for (const k of kids) e.append(k);
  return e;
}
function show(...kids) { card.replaceChildren(...kids); }
function state(title, text, spin) {
  show(el("div", {class: "state"}, ...(spin ? [el("div", {class: "spin"})] : []), el("h1", {}, title), el("p", {class: "sub"}, text)));
}
function fail(kind) {
  if (finished) return;
  finished = true;
  try { pc && pc.close(); } catch {}
  try { ws && ws.close(); } catch {}
  if (kind === "offline") state("The sender is offline", "EasySend isn't open on the device that shared this. Ask them to open it, then reload this page.");
  else if (kind === "gone") state("This link has ended", "It expired, reached its download limit, or the sender stopped sharing.");
  else if (kind === "unsupported") state("This browser can't connect", "Open the link in a recent Chrome, Safari, Firefox or Edge.");
  else {
    state("Couldn't connect directly", "Some networks don't allow a direct connection between devices, often mobile data or office Wi-Fi. Try another network, or ask the sender to share on the same Wi-Fi as you.");
    card.append(el("p", {class: "size", style: "text-align:center;margin-top:14px;opacity:.75"}, diagnosis()));
  }
}
// What the connection attempt found, for telling why it failed.
const seen = {answer: false, mine: {}, theirs: {}, state: "new"};
function count(where, c) { const t = (c && c.candidate && (c.candidate.match(/ typ (\w+)/) || [])[1]) || "?"; where[t] = (where[t] || 0) + 1; }
function routes(m) { return Object.entries(m).map(([k, v]) => v + " " + ({host: "local", srflx: "public", prflx: "peer", relay: "relay"}[k] || k)).join(", ") || "none"; }
function diagnosis() {
  return "Details: " + (seen.answer ? "the sender's device answered" : "no answer from the sender's device") +
    " · this browser's routes: " + routes(seen.mine) + " · the sender's routes: " + routes(seen.theirs) + " · " + seen.state;
}
function size(n) {
  const u = ["B", "KB", "MB", "GB", "TB"]; let i = 0;
  while (n >= 1000 && i < u.length - 1) { n /= 1000; i++; }
  return (i ? n.toFixed(n < 10 ? 1 : 0) : n) + " " + u[i];
}

// --- connecting ---------------------------------------------------------
function connect() {
  if (!window.RTCPeerConnection) return fail("unsupported");
  pc = new RTCPeerConnection({iceServers: [{urls: ["stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"]}]});
  dc = pc.createDataChannel("easysend", {ordered: true});
  dc.binaryType = "arraybuffer";
  ws = new WebSocket((location.protocol === "https:" ? "wss://" : "ws://") + location.host + "/signal/" + DEV);
  const queue = [];
  const sig = m => ws.readyState === 1 ? ws.send(JSON.stringify(m)) : queue.push(m);
  pc.onicecandidate = e => { if (e.candidate) { count(seen.mine, e.candidate.toJSON()); sig({t: "ice", c: e.candidate.toJSON()}); } };
  pc.oniceconnectionstatechange = () => { seen.state = "ICE " + pc.iceConnectionState; };
  pc.onconnectionstatechange = () => { if (pc.connectionState === "failed") fail("direct"); };
  ws.onopen = async () => {
    const offer = await pc.createOffer();
    await pc.setLocalDescription(offer);
    ws.send(JSON.stringify({t: "offer", sdp: offer.sdp}));
    for (const m of queue.splice(0)) ws.send(JSON.stringify(m));
  };
  // The sender's candidates can arrive before its answer is applied:
  // they wait for it, rather than being added too early and lost.
  let remoteSet = false;
  const early = [];
  const addCandidate = c => pc.addIceCandidate(c).catch(err => console.warn("candidate", err));
  ws.onmessage = async e => {
    const m = JSON.parse(e.data);
    if (m.t === "offline") fail("offline");
    else if (m.t === "answer") {
      seen.answer = true;
      await pc.setRemoteDescription({type: "answer", sdp: m.sdp});
      remoteSet = true;
      for (const c of early.splice(0)) await addCandidate(c);
    } else if (m.t === "ice" && m.c) {
      count(seen.theirs, m.c);
      if (remoteSet) await addCandidate(m.c); else early.push(m.c);
    }
  };
  ws.onerror = () => { if (!dc || dc.readyState !== "open") fail("direct"); };
  dc.onopen = () => { clearTimeout(timer); hello(); };
  dc.onclose = () => { if (!finished && share) state("The sender went away", "The connection to their device closed. Reload the page to try again."); };
  dc.onmessage = e => {
    if (typeof e.data !== "string") { onBytes && onBytes(new Uint8Array(e.data)); return; }
    const r = JSON.parse(e.data);
    if (r.op === "share") { share = r.share; list(); }
    else if (r.op === "pin") askPIN(r.wrong, r.locked);
    else if (r.op === "gone") fail("gone");
    else if (r.op === "error" && onBytes) onBytes(null, r.msg);
  };
  const timer = setTimeout(() => { if (dc.readyState !== "open") fail("direct"); }, 25000);
}
function hello() { dc.send(JSON.stringify({op: "hello", token: TOKEN, pin})); }

function askPIN(wrong, locked) {
  const input = el("input", {inputmode: "numeric", autocomplete: "one-time-code", placeholder: "PIN", style: "text-align:center;font-size:22px;letter-spacing:.3em"});
  const go = () => { pin = input.value.trim(); if (pin) hello(); };
  input.addEventListener("keydown", e => { if (e.key === "Enter") go(); });
  show(el("div", {style: "max-width:420px;margin:0 auto;text-align:center"},
    el("h1", {}, "Protected link"), el("p", {class: "sub"}, "Enter the PIN shown on the sender's device."),
    input,
    ...(locked ? [el("p", {class: "err"}, "Too many wrong PINs.")] : wrong ? [el("p", {class: "err"}, "That PIN isn't right. Try again.")] : []),
    el("button", {class: "btn", style: "width:100%;margin-top:16px", onclick: go}, "Unlock")));
  input.focus();
}

// --- the files -----------------------------------------------------------
function list() {
  document.getElementById("from").textContent = share.device;
  const files = share.files;
  const total = files.reduce((n, f) => n + f.size, 0);
  const rows = files.map((f, i) => {
    const meta = el("div", {class: "meta"}, el("div", {class: "name"}, f.kind === "text" ? "Text message" : f.base));
    if (f.kind === "text") {
      const t = el("p", {class: "text"}, f.text);
      meta.append(t);
      const copy = el("button", {class: "btn small ghost", onclick: () => navigator.clipboard.writeText(f.text).then(() => copy.textContent = "Copied ✓")}, "Copy");
      return el("div", {class: "row"}, el("div", {class: "ico"}, "≡"), meta, copy);
    }
    const sub = el("div", {class: "size"}, (f.dir ? f.dir + " · " : "") + size(f.size));
    const bar = el("div", {class: "bar hidden"}, el("i"));
    meta.append(sub, bar);
    const btn = el("button", {class: "btn small"}, "Save");
    f.ui = {btn, bar, sub};
    btn.onclick = () => enqueue(i);
    return el("div", {class: "row"}, el("div", {class: "ico"}, "↓"), meta, btn);
  });
  const savable = files.filter(f => f.kind !== "text");
  const head = el("div", {class: "top"}, el("div", {},
    el("h1", {}, files.length === 1 ? "A file for you" : files.length + " items for you"),
    el("p", {class: "sub"}, "From ", el("b", {}, share.device), " · " + size(total))));
  if (savable.length > 1) head.append(el("button", {class: "btn", onclick: () => files.forEach((f, i) => f.kind !== "text" && enqueue(i))}, "Save all"));
  show(head, el("div", {class: "list"}, ...rows));
}

const waiting = [];
let busy = false;
function enqueue(i) {
  const f = share.files[i];
  if (f.queued) return;
  f.queued = true;
  f.ui.btn.disabled = true;
  f.ui.btn.textContent = "Waiting…";
  waiting.push(i);
  next();
}
async function next() {
  if (busy || !waiting.length) return;
  busy = true;
  const i = waiting.shift();
  try { await download(i); } catch (e) {
    const f = share.files[i];
    f.ui.btn.disabled = false; f.ui.btn.textContent = "Try again"; f.queued = false;
    f.ui.sub.textContent = "Didn't finish: " + (e && e.message || e);
  }
  busy = false;
  next();
}

// download fetches file i in chunks, a few asked ahead, into a sink.
async function download(i) {
  const f = share.files[i];
  const sink = await openSink(f);
  f.ui.btn.textContent = "Saving…";
  f.ui.bar.classList.remove("hidden");
  let asked = 0, got = 0;
  const start = Date.now();
  await new Promise((resolve, reject) => {
    const ask = () => {
      while (asked < f.size && asked - got < AHEAD * CHUNK) {
        const len = Math.min(CHUNK, f.size - asked);
        dc.send(JSON.stringify({op: "get", file: i, offset: asked, length: len}));
        asked += len;
      }
    };
    onBytes = (b, err) => {
      if (!b) { reject(new Error(err || "the sender stopped")); return; }
      got += b.length; // before write: handing it to the worker empties it
      sink.write(b);
      const pct = f.size ? got / f.size : 1;
      f.ui.bar.firstChild.style.width = (pct * 100).toFixed(1) + "%";
      const secs = (Date.now() - start) / 1000;
      f.ui.sub.textContent = size(got) + " of " + size(f.size) + (secs > 1 ? " · " + size(got / secs) + "/s" : "");
      if (got >= f.size) resolve(); else ask();
    };
    dc.addEventListener("close", () => reject(new Error("the connection closed")), {once: true});
    if (f.size === 0) resolve(); else ask();
  }).finally(() => { onBytes = null; });
  await sink.close();
  f.ui.btn.textContent = "Saved ✓";
  f.ui.sub.textContent = size(f.size) + " · saved";
}

// --- saving --------------------------------------------------------------
let sw = null;
async function streamWorker() {
  // Safari can't save a download streamed by a service worker.
  const safari = /^((?!chrome|android|crios|fxios).)*safari/i.test(navigator.userAgent);
  if (safari || !("serviceWorker" in navigator)) return null;
  if (sw) return sw;
  try {
    await navigator.serviceWorker.register("/sw.js");
    await navigator.serviceWorker.ready;
    if (!navigator.serviceWorker.controller) {
      await new Promise(r => { navigator.serviceWorker.addEventListener("controllerchange", r, {once: true}); setTimeout(r, 3000); });
    }
    sw = navigator.serviceWorker.controller;
  } catch { sw = null; }
  return sw;
}
async function openSink(f) {
  const worker = await streamWorker();
  if (worker) {
    const id = Math.random().toString(36).slice(2);
    const ch = new MessageChannel();
    worker.postMessage({type: "download", id, name: f.base, mime: f.mime || "application/octet-stream", size: f.size}, [ch.port2]);
    await new Promise(r => { ch.port1.onmessage = r; });
    // A hidden frame opens the stream: the worker answers it as a
    // download, which the browser saves to disk as it arrives.
    const frame = el("iframe", {src: "/dl/" + id, hidden: "", style: "display:none"});
    document.body.append(frame);
    return {
      write: b => ch.port1.postMessage(b, [b.buffer]),
      close: async () => { ch.port1.postMessage("end"); setTimeout(() => frame.remove(), 10000); },
    };
  }
  const parts = [];
  return {
    write: b => parts.push(b),
    close: async () => {
      const url = URL.createObjectURL(new Blob(parts, {type: f.mime || "application/octet-stream"}));
      const a = el("a", {href: url, download: f.base});
      document.body.append(a); a.click(); a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    },
  };
}

connect();
`;
