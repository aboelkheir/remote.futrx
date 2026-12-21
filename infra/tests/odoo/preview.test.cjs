const test = require("node:test");
const assert = require("node:assert/strict");
const http = require("node:http");
const { once } = require("node:events");
const bridge = require("../../../backend/internal/modules/container/service/image/odoo-preview.cjs");
test("preview preserves path, method, body and upgrade while allowing Vite localhost", async (t) => {
  const app = http.createServer(async (req, res) => {
    let body = "";
    for await (const chunk of req) body += chunk;
    res.end(JSON.stringify([req.headers.host, req.url, req.method, body]));
  });
  app.on("upgrade", (req, socket) => {
    socket.end(
      "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\nhello",
    );
  });
  async function listen(server) {
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    t.after(() => server.close());
    return server.address().port;
  }
  const port = await listen(app);
  const url = "http://127.0.0.1:" + (await listen(bridge(port, "127.0.0.1")));
  const res = await fetch(url + "/assets/demo?q=1", {
    method: "POST",
    body: "data",
  });
  assert.deepEqual(await res.json(), [
    "localhost:" + port,
    "/assets/demo?q=1",
    "POST",
    "data",
  ]);
  const req = http.get(url, {
    headers: { Connection: "Upgrade", Upgrade: "websocket" },
  });
  const [reply, socket, head] = await once(req, "upgrade");
  assert.equal(reply.statusCode, 101);
  let result = head.toString();
  for await (const chunk of socket) result += chunk;
  assert.equal(result, "hello");
});
