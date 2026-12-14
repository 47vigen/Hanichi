import fs from 'node:fs';
import {createRequire} from 'node:module';
import path from 'node:path';

import tailwindcss from '@tailwindcss/vite';
import {tanstackRouter} from '@tanstack/router-plugin/vite';
import react from '@vitejs/plugin-react';
import {defineConfig, type Plugin} from 'vite';

const PYODIDE_ASSETS = [
  'pyodide.mjs',
  'pyodide.asm.mjs',
  'pyodide.asm.wasm',
  'python_stdlib.zip',
  'pyodide-lock.json'
] as const;

const MIME_BY_EXT: Record<string, string> = {
  '.mjs': 'text/javascript; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.wasm': 'application/wasm',
  '.zip': 'application/zip',
  '.json': 'application/json; charset=utf-8'
};

/**
 * Self-hosts Pyodide runtime assets from `node_modules/pyodide` under `/pyodide/`
 * in both dev server and production build (`dist/pyodide/`) with zero CDN requests.
 */
function pyodideSelfHostPlugin(): Plugin {
  const require = createRequire(import.meta.url);
  const pyodideDir = path.dirname(require.resolve('pyodide/package.json'));
  let outDir = 'dist';

  return {
    name: 'hanichi-pyodide-self-host',
    configResolved(config) {
      outDir = config.build.outDir;
    },
    configureServer(server) {
      server.middlewares.use('/pyodide', (req, res, next) => {
        const rawPath = (req.url ?? '/').split('?')[0] ?? '/';
        const fileName = path.basename(rawPath);
        if (!PYODIDE_ASSETS.includes(fileName as (typeof PYODIDE_ASSETS)[number])) {
          next();
          return;
        }
        const filePath = path.join(pyodideDir, fileName);
        if (!fs.existsSync(filePath)) {
          next();
          return;
        }
        const ext = path.extname(fileName);
        res.setHeader('Content-Type', MIME_BY_EXT[ext] ?? 'application/octet-stream');
        res.setHeader('Cache-Control', 'public, max-age=3600');
        fs.createReadStream(filePath).pipe(res);
      });
    },
    closeBundle() {
      const targetDir = path.resolve(outDir, 'pyodide');
      fs.mkdirSync(targetDir, {recursive: true});
      for (const fileName of PYODIDE_ASSETS) {
        const src = path.join(pyodideDir, fileName);
        if (fs.existsSync(src)) {
          fs.copyFileSync(src, path.join(targetDir, fileName));
        }
      }
    }
  };
}

export default defineConfig({
  plugins: [
    // Must come before react(): generates app/routeTree.gen.ts from app/routes.ts
    tanstackRouter({
      target: 'react',
      autoCodeSplitting: true,
      routesDirectory: './app',
      virtualRouteConfig: './app/routes.ts',
      generatedRouteTree: './app/routeTree.gen.ts'
    }),
    react(),
    tailwindcss(),
    pyodideSelfHostPlugin()
  ],
  resolve: {tsconfigPaths: true},
  worker: {format: 'es'},
  server: {
    port: 5173,
    proxy: {
      '/api/ws': {
        target: 'http://127.0.0.1:8080',
        ws: true
      },
      '/api': 'http://127.0.0.1:8080'
    }
  }
});
