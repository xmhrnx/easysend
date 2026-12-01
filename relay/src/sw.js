// The service worker behind the download page: it hands a file streaming
// in over the direct connection to the browser as a download, so it goes
// to disk as it arrives instead of filling memory.

export const sw = `
const downloads = new Map();
self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", e => e.waitUntil(self.clients.claim()));
self.addEventListener("message", e => {
  if (!e.data || e.data.type !== "download") return;
  const port = e.ports[0];
  let ctl;
  const stream = new ReadableStream({ start(c) { ctl = c; } });
  port.onmessage = m => {
    if (m.data === "end") ctl.close();
    else if (m.data === "abort") ctl.error(new Error("aborted"));
    else ctl.enqueue(new Uint8Array(m.data));
  };
  downloads.set(e.data.id, {stream, name: e.data.name, mime: e.data.mime, size: e.data.size});
  port.postMessage("ready");
});
self.addEventListener("fetch", e => {
  const u = new URL(e.request.url);
  if (!u.pathname.startsWith("/dl/")) return;
  const d = downloads.get(u.pathname.slice(4));
  if (!d) return;
  downloads.delete(u.pathname.slice(4));
  e.respondWith(new Response(d.stream, {headers: {
    "Content-Type": d.mime,
    "Content-Length": String(d.size),
    "Content-Disposition": "attachment; filename*=UTF-8''" + encodeURIComponent(d.name),
  }}));
});
`;
