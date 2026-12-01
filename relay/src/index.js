// EasySend relay: introduces a browser to a sending device, then gets out
// of the way.
//
// A device sharing links keeps a WebSocket open here (/connect/<device>).
// Someone opening a link (/d/<device>/<token>) gets a page that opens its
// own WebSocket (/signal/<device>); the relay passes the two sides'
// connection details (WebRTC offer, answer, candidates) between them, and
// they connect directly. The files go straight from the device to the
// browser: nothing but those few messages passes through here, and
// nothing is stored except each device's ID and a hash of its secret.

import { page } from "./page.js";
import { sw } from "./sw.js";

const enc = new TextEncoder();
const idPattern = /^[0-9a-f]{32}$/;
const tokenPattern = /^[A-Za-z0-9_-]{8,64}$/;

async function sha256(s) {
  const d = await crypto.subtle.digest("SHA-256", enc.encode(s));
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

const html = (body, status = 200) =>
  new Response(body, { status, headers: { "content-type": "text/html; charset=utf-8", "cache-control": "no-store", "x-robots-tag": "noindex", "referrer-policy": "no-referrer" } });

export default {
  async fetch(req, env) {
    const url = new URL(req.url);
    const parts = url.pathname.split("/");
    if (url.pathname === "/sw.js") {
      return new Response(sw, { headers: { "content-type": "text/javascript; charset=utf-8", "cache-control": "no-cache" } });
    }
    if (parts[1] === "d" && idPattern.test(parts[2] || "") && tokenPattern.test(parts[3] || "") && parts.length === 4) {
      return html(page());
    }
    if (["connect", "signal"].includes(parts[1]) && idPattern.test(parts[2] || "") && parts.length === 3) {
      return env.DEVICE.get(env.DEVICE.idFromName(parts[2])).fetch(req);
    }
    if (url.pathname === "/") {
      return new Response("EasySend relay. Links from EasySend open here.", { headers: { "content-type": "text/plain; charset=utf-8" } });
    }
    return new Response("Not found", { status: 404 });
  },
};

// The most browsers waiting on one device at once.
const maxBrowsers = 32;
// The largest message passed on: connection details are small.
const maxMessage = 16 << 10;

export class Device {
  constructor(state) {
    this.state = state;
    state.setWebSocketAutoResponse(new WebSocketRequestResponsePair("ping", "pong"));
  }

  async authorized(req) {
    const auth = req.headers.get("authorization") || "";
    const secret = auth.startsWith("Bearer ") ? auth.slice(7) : "";
    if (secret.length < 32) return false;
    const want = await this.state.storage.get("secret");
    const got = await sha256(secret);
    if (!want) {
      await this.state.storage.put("secret", got); // first use claims the ID
      return true;
    }
    return want === got;
  }

  device() {
    const all = this.state.getWebSockets("device");
    return all.length ? all[all.length - 1] : null;
  }

  async fetch(req) {
    if (req.headers.get("upgrade") !== "websocket") return new Response("WebSocket expected", { status: 426 });
    const kind = new URL(req.url).pathname.split("/")[1];
    const [client, server] = Object.values(new WebSocketPair());
    if (kind === "connect") {
      if (!(await this.authorized(req))) return new Response("Forbidden", { status: 403 });
      for (const old of this.state.getWebSockets("device")) {
        try { old.close(1000, "replaced"); } catch {}
      }
      this.state.acceptWebSocket(server, ["device"]);
    } else {
      if (this.state.getWebSockets().length > maxBrowsers) return new Response("Busy", { status: 503 });
      const sid = crypto.randomUUID().replaceAll("-", "");
      this.state.acceptWebSocket(server, ["browser", "b:" + sid]);
      if (!this.device()) {
        server.send(JSON.stringify({ t: "offline" }));
        server.close(1000, "offline");
      }
    }
    return new Response(null, { status: 101, webSocket: client });
  }

  sidOf(ws) {
    const tag = this.state.getTags(ws).find((t) => t.startsWith("b:"));
    return tag ? tag.slice(2) : "";
  }

  webSocketMessage(ws, msg) {
    if (typeof msg !== "string" || msg.length > maxMessage) return;
    if (this.state.getTags(ws).includes("device")) {
      // From the device, for one browser: {t:"sig", sid, d}.
      let m;
      try { m = JSON.parse(msg); } catch { return; }
      if (m.t !== "sig" || typeof m.sid !== "string") return;
      for (const b of this.state.getWebSockets("b:" + m.sid)) {
        try { b.send(JSON.stringify(m.d)); } catch {}
      }
      return;
    }
    // From a browser, for the device.
    const dev = this.device();
    if (!dev) {
      try { ws.send(JSON.stringify({ t: "offline" })); ws.close(1000, "offline"); } catch {}
      return;
    }
    let d;
    try { d = JSON.parse(msg); } catch { return; }
    if (!d || !["offer", "ice"].includes(d.t)) return;
    try { dev.send(JSON.stringify({ t: "sig", sid: this.sidOf(ws), d })); } catch {}
  }

  webSocketClose(ws, code, reason) {
    const tags = this.state.getTags(ws);
    if (tags.includes("browser")) {
      const dev = this.device();
      if (dev) {
        try { dev.send(JSON.stringify({ t: "close", sid: this.sidOf(ws) })); } catch {}
      }
    } else if (tags.includes("device")) {
      for (const b of this.state.getWebSockets("browser")) {
        try { b.send(JSON.stringify({ t: "offline" })); } catch {}
      }
    }
    try { ws.close(code, reason); } catch {}
  }

  webSocketError(ws) {
    this.webSocketClose(ws, 1011, "error");
  }
}
