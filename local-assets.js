import { createReadStream, statSync } from 'node:fs';
import { resolve, sep } from 'node:path';

const root = resolve('asset-dist');
const types = {png:'image/png',jpg:'image/jpeg',jpeg:'image/jpeg',webp:'image/webp',svg:'image/svg+xml',gif:'image/gif',avif:'image/avif',pdf:'application/pdf',json:'application/json',csv:'text/csv'};
export function serveAssets(server) {
  server.middlewares.use('/content/assets', (req,res,next) => {
    let path;
    try {
      path = resolve(root,'.'+decodeURIComponent(req.url.split('?')[0]));
    } catch {
      res.writeHead(400).end();
      return;
    }
    if (!path.startsWith(root+sep) || !statSync(path,{throwIfNoEntry:false})?.isFile()) return next();
    res.setHeader('Content-Type',types[path.split('.').pop().toLowerCase()] || 'application/octet-stream');
    createReadStream(path).on('error',next).pipe(res);
  });
}
