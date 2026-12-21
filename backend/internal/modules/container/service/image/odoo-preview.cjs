#!/usr/bin/env node
// Publish one explicitly selected HTTP app on the project's private IPv4.
// Never scan or forward unrelated loopback services.
const http = require("node:http");
const os = require("node:os");
const { pipeline } = require("node:stream");

function bridge(port, target) {
  const server = http.createServer();
  function forward(req, res, head) {
    const upgrade = head !== undefined;
    if (!req.url.startsWith("/") || req.method === "CONNECT") {
      res.destroy();
      return;
    }
    const headers = { ...req.headers, host: "localhost:" + port };
    delete headers["proxy-authorization"];
    const out = http.request({
      hostname: target,
      port,
      method: req.method,
      path: req.url,
      headers,
      agent: false,
    });
    function fail() {
      if (upgrade || res.headersSent) return res.destroy();
      res.writeHead(502).end("Preview server unavailable");
    }
    out.on("error", fail);
    out.on("response", (reply) => {
      if (upgrade) {
        reply.destroy();
        return fail();
      }
      res.writeHead(reply.statusCode, reply.headers);
      pipeline(reply, res, () => {});
    });
    if (upgrade) {
      out.on("upgrade", (reply, socket, data) => {
        res.write("HTTP/1.1 101 Switching Protocols\r\n");
        for (let i = 0; i < reply.rawHeaders.length; i += 2) {
          res.write(
            reply.rawHeaders[i] + ": " + reply.rawHeaders[i + 1] + "\r\n",
          );
        }
        res.write("\r\n");
        if (data.length) res.write(data);
        if (head.length) socket.write(head);
        pipeline(socket, res, socket, () => {});
      });
      out.end();
    } else {
      res.once("close", () => out.destroy());
      req.pipe(out);
    }
  }
  server.on("request", forward);
  server.on("upgrade", forward);
  return server;
}
if (require.main === module) {
  const port = Number(process.argv[2]);
  const target = process.argv[3] || "127.0.0.1";
  if (
    !Number.isInteger(port) ||
    port < 1024 ||
    port > 65535 ||
    !["127.0.0.1", "::1"].includes(target)
  )
    throw Error("Usage: odoo-preview PORT [127.0.0.1|::1]");
  const address = os
    .networkInterfaces()
    .eth0?.find((i) => i.family === "IPv4" && !i.internal)?.address;
  if (!address) throw Error("Missing project eth0 IPv4");
  bridge(port, target).listen(port, address);
}
module.exports = bridge;
