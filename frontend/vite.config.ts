import fs from 'node:fs';
import {createRequire} from 'node:module';
import path from 'node:path';

import tailwindcss from '@tailwindcss/vite';
import {tanstackRouter} from '@tanstack/router-plugin/vite';
import react from '@vitejs/plugin-react';
import {defineConfig, type Plugin} from 'vite';
import {VitePWA} from 'vite-plugin-pwa';

import packageJson from './package.json' with {type: 'json'};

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

/**
 * One id per build: the deploy's `BUILD_ID` when given, else the UTC build time (`YYYYMMDD.HHmm`).
 * `version` changes only when package.json is bumped.
 */
const BUILD_ID =
  process.env.BUILD_ID || new Date().toISOString().slice(0, 16).replace(/[-:]/g, '').replace('T', '.');
const APP_VERSION = packageJson.version;

/**
 * Emits `/version.json` so an old tab can tell the user which version is waiting
 * (its own bundle only knows its own version).
 */
function versionFilePlugin(): Plugin {
  return {
    name: 'hanichi-version-file',
    apply: 'build',
    generateBundle() {
      this.emitFile({
        type: 'asset',
        fileName: 'version.json',
        source: JSON.stringify({version: APP_VERSION, buildId: BUILD_ID})
      });
    }
  };
}

export default defineConfig({
  define: {
    __APP_VERSION__: JSON.stringify(APP_VERSION),
    __BUILD_ID__: JSON.stringify(BUILD_ID)
  },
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
    pyodideSelfHostPlugin(),
    versionFilePlugin(),
    VitePWA({
      strategies: 'injectManifest',
      srcDir: 'app',
      filename: 'sw.ts',
      registerType: 'prompt',
      injectRegister: false,
      manifest: false,
      injectManifest: {
        rollupFormat: 'es',
        maximumFileSizeToCacheInBytes: 4_000_000,
        globPatterns: ['**/*.{js,css,html,ico,png,svg,woff2,webmanifest}'],
        // Pyodide is cached on first use; iOS splash screens are only read at launch by iOS itself;
        // the static SEO landing page and crawler files stay outside the logged-in app shell cache.
        globIgnores: [
          'pyodide/**',
          'splash_screens/**',
          'webfont/licensed/**',
          'landing.html',
          'landing.css',
          'landing.js',
          'og-image.png',
          'robots.txt',
          'sitemap.xml'
        ]
      },
      devOptions: {enabled: false}
    })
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
