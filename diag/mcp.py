import json, sys, urllib.request
req = urllib.request.Request("http://127.0.0.1:7600/mcp", data=json.dumps({"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":sys.argv[1],"arguments":json.loads(sys.argv[2]) if len(sys.argv)>2 else {}}}).encode(),
    headers={"Content-Type":"application/json","Accept":"application/json, text/event-stream"})
body = urllib.request.urlopen(req, timeout=30).read().decode()
if "data:" in body[:20] or body.startswith("event"):
    body = [l[5:] for l in body.splitlines() if l.startswith("data:")][0]
r = json.loads(body)
for c in r.get("result", {}).get("content", []):
    if c.get("type") == "text": print(c["text"][:3000])
