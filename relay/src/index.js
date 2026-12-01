// EasySend relay.
//
// A device sharing files keeps a WebSocket open here (/connect/<device>).
// When someone opens one of its links (/d/<device>/s/<token>...), the
// relay passes the request down that socket; the device answers with
// POSTs to /resp/<device>/<request>, streamed into the browser's response
// as they arrive. Nothing is stored: the device sends only as fast as the
// browser takes, and a response arrives in parts below Cloudflare's
// request size limit.
//
// One Durable Object per device holds its socket and the requests in
// flight. A device claims its ID with a secret on first use.

const enc = new TextEncoder();

async function sha256(s) {
  const d = await crypto.subtle.digest("SHA-256", enc.encode(s));
  return [...new Uint8Array(d)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

const idPattern = /^[0-9a-f]{32}$/;

export default {
  async fetch(req, env) {
    const url = new URL(req.url);
    const parts = url.pathname.split("/");
    // /connect/<dev>, /resp/<dev>/<rid>, /d/<dev>/...
    if (["connect", "resp", "d"].includes(parts[1]) && idPattern.test(parts[2] || "")) {
      const stub = env.DEVICE.get(env.DEVICE.idFromName(parts[2]));
      return stub.fetch(req);
    }
    if (url.pathname === "/") {
      return new Response("EasySend relay. Links from EasySend open here.", { headers: { "content-type": "text/plain; charset=utf-8" } });
    }
    return new Response("Not found", { status: 404 });
  },
};

// Paths a browser may reach on a device: its share pages and files.
function allowed(method, path) {
  if (/^\/s\/[A-Za-z0-9_-]+(\/f\/\d+|\/zip)?$/.test(path)) return method === "GET" || method === "HEAD";
  if (/^\/s\/[A-Za-z0-9_-]+\/pin$/.test(path)) return method === "POST";
  return false;
}

// Request headers worth passing to the device.
const passHeaders = ["range", "if-range", "if-none-match", "if-modified-since", "cookie", "content-type", "user-agent", "accept-language"];
// Response headers the device may set.
const keepHeaders = ["content-type", "content-disposition", "content-length", "content-range", "accept-ranges",
  "etag", "last-modified", "cache-control", "location", "set-cookie", "x-content-type-options", "referrer-policy", "x-frame-options"];

const answerTimeout = 30_000;

function page(status, title, text) {
  const html = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="dark light"><title>${title} · EasySend</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0A0A0B;color:#EDEDEF;font:16px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;padding:24px}
@media (prefers-color-scheme:light){body{background:#F4F4F6;color:#18181B}}
div{max-width:420px;text-align:center}h1{font-size:24px;margin:0 0 8px}p{opacity:.7;margin:0}</style></head>
<body><div><h1>${title}</h1><p>${text}</p></div></body></html>`;
  return new Response(html, { status, headers: { "content-type": "text/html; charset=utf-8", "cache-control": "no-store", "x-robots-tag": "noindex" } });
}

export class Device {
  constructor(state, env) {
    this.state = state;
    // Requests waiting for, or receiving, the device's answer.
    this.pending = new Map();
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

  async fetch(req) {
    const url = new URL(req.url);
    const parts = url.pathname.split("/");
    switch (parts[1]) {
      case "connect":
        return this.connect(req);
      case "resp":
        return this.answer(req, parts[3] || "");
      case "d":
        return this.browse(req, url, "/" + parts.slice(3).join("/"));
    }
    return new Response("Not found", { status: 404 });
  }

  // connect takes the device's WebSocket; a newer one replaces older ones.
  async connect(req) {
    if (req.headers.get("upgrade") !== "websocket") return new Response("WebSocket expected", { status: 426 });
    if (!(await this.authorized(req))) return new Response("Forbidden", { status: 403 });
    for (const old of this.state.getWebSockets()) {
      try { old.close(1000, "replaced"); } catch {}
    }
    const [client, server] = Object.values(new WebSocketPair());
    this.state.acceptWebSocket(server);
    return new Response(null, { status: 101, webSocket: client });
  }

  webSocketMessage() {}
  webSocketClose(ws, code, reason) {
    try { ws.close(code, reason); } catch {}
  }

  // browse passes a browser's request to the device and returns its
  // answer as it streams in.
  async browse(req, url, path) {
    if (!allowed(req.method, path)) return page(404, "Not found", "This link isn't right, or it was shortened.");
    const sockets = this.state.getWebSockets();
    if (sockets.length === 0) {
      return page(503, "The sender is offline", "EasySend isn't open on the device that shared this. Ask them to open it, then try again.");
    }
    const headers = {};
    for (const h of passHeaders) {
      const v = req.headers.get(h);
      if (v) headers[h] = v;
    }
    let body = "";
    if (req.method === "POST") {
      const text = await req.text();
      if (text.length > 4096) return new Response("Too large", { status: 413 });
      body = text;
    }
    const rid = crypto.randomUUID().replaceAll("-", "");
    const answered = new Promise((resolve) => {
      const timer = setTimeout(() => {
        this.pending.delete(rid);
        resolve(page(504, "No answer", "The sender's device didn't answer. Check that EasySend is open there and try again."));
      }, answerTimeout);
      this.pending.set(rid, { resolve, timer, writer: null });
    });
    sockets[sockets.length - 1].send(JSON.stringify({ t: "req", id: rid, m: req.method, p: path, q: url.search.slice(1), h: headers, b: body }));
    return answered;
  }

  // answer takes one part of the device's response to request rid: the
  // first sets the status and headers, each pipes its body into the
  // browser's stream, and the last (X-Last) ends it.
  async answer(req, rid) {
    if (!(await this.authorized(req))) return new Response("Forbidden", { status: 403 });
    const p = this.pending.get(rid);
    if (!p) return new Response("Gone", { status: 410 }); // the browser left
    const last = req.headers.get("x-last") === "1";
    if (!p.writer) {
      clearTimeout(p.timer);
      const status = parseInt(req.headers.get("x-status") || "200", 10);
      let given = {};
      try { given = JSON.parse(req.headers.get("x-headers") || "{}"); } catch {}
      const headers = new Headers({ "x-robots-tag": "noindex" });
      for (const h of keepHeaders) if (given[h]) headers.set(h, given[h]);
      const noBody = req.method === "HEAD" || status === 204 || status === 304 || (status >= 300 && status < 400 && !given["content-length"]);
      if (noBody && last) {
        this.pending.delete(rid);
        p.resolve(new Response(null, { status, headers }));
        return new Response("ok");
      }
      const length = parseInt(given["content-length"] || "", 10);
      const stream = Number.isFinite(length) && length >= 0 ? new FixedLengthStream(length) : new TransformStream();
      p.writer = stream.writable;
      p.resolve(new Response(stream.readable, { status, headers }));
    }
    try {
      if (req.body) await req.body.pipeTo(p.writer, { preventClose: true });
      if (last) {
        this.pending.delete(rid);
        await p.writer.close();
      }
    } catch (e) {
      this.pending.delete(rid);
      try { await p.writer.abort(e); } catch {}
      return new Response("Browser gone", { status: 410 });
    }
    return new Response("ok");
  }
}
