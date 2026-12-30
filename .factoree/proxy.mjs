import http from 'node:http';
import net from 'node:net';

const listenPort = Number(process.env.PREVIEW_PORT || 3000);
const apiPort = Number(process.env.API_PORT || 8181);
const webPort = Number(process.env.WEB_PORT || 3001);
const idpPort = Number(process.env.IDP_PORT || 8081);

function targetFor(rawUrl) {
  const path = (rawUrl || '/').split('?')[0];
  if (path === '/me' || path === '/query') return { port: apiPort, kind: 'api' };
  if (path === '/isalive' || path === '/default' || path.startsWith('/default/')) return { port: idpPort, kind: 'idp' };
  return { port: webPort, kind: 'web' };
}

const server = http.createServer((req, res) => {
  const target = targetFor(req.url);
  const headers = { ...req.headers };
  if (target.kind === 'idp') headers.host = `localhost:${listenPort}`;
  const upstream = http.request(
    { hostname: '127.0.0.1', port: target.port, path: req.url, method: req.method, headers },
    (upstreamRes) => {
      res.writeHead(upstreamRes.statusCode || 502, upstreamRes.headers);
      upstreamRes.pipe(res);
    }
  );
  upstream.on('error', () => {
    if (!res.headersSent) res.writeHead(502, { 'content-type': 'text/plain' });
    res.end('bad gateway');
  });
  req.pipe(upstream);
});

server.on('upgrade', (req, socket, head) => {
  const target = targetFor(req.url);
  const upstream = net.connect(target.port, '127.0.0.1', () => {
    let headers = `${req.method} ${req.url} HTTP/${req.httpVersion}\r\n`;
    for (let i = 0; i < req.rawHeaders.length; i += 2) {
      const name = req.rawHeaders[i];
      const value = req.rawHeaders[i + 1];
      headers += `${name}: ${value}\r\n`;
    }
    headers += '\r\n';
    upstream.write(headers);
    if (head && head.length) upstream.write(head);
    upstream.pipe(socket);
    socket.pipe(upstream);
  });
  upstream.on('error', () => socket.destroy());
  socket.on('error', () => upstream.destroy());
});

server.listen(listenPort, '0.0.0.0', () => {
  console.log(`preview proxy listening on 0.0.0.0:${listenPort}`);
});
