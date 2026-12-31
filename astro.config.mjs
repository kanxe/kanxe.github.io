import { defineConfig } from 'astro/config';
import { resolve, sep } from 'node:path';
import { serveAssets } from './local-assets.js';
export default defineConfig({
  site:process.env.SITE_URL || 'http://localhost:4321',
  redirects: {'/blog':'/articles/', '/research':'/articles/'},
  vite:{plugins:[{
    name:'kanxe-local-content',
    configureServer(server) {
      serveAssets(server);
      const content = resolve(process.env.CONTENT_ROOT || '../content');
      server.watcher.add(content);
      server.watcher.on('all',(_,path) => {
        if (path.startsWith(content+sep)) server.restart();
      });
    },

  }]}
});
