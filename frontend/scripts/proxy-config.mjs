// Generates proxy.conf.generated.json for the Angular dev server from the
// environment, so the dev proxy follows BACKEND_URL instead of a hardcoded
// host. Runs automatically via the pnpm "prestart" script.
import { writeFileSync } from 'node:fs';

const backendUrl = process.env.BACKEND_URL || 'http://127.0.0.1:8030';

// Media is served by the backend (which reads it from SeaweedFS), so both
// paths go to the same origin.
const proxy = {
  '/query': {
    target: backendUrl,
    changeOrigin: true,
    secure: false,
  },
  '/products': {
    target: backendUrl,
    changeOrigin: true,
    secure: false,
  },
  '/login-screen': {
    target: backendUrl,
    changeOrigin: true,
    secure: false,
  },
};

writeFileSync(
  new URL('../proxy.conf.generated.json', import.meta.url),
  `${JSON.stringify(proxy, null, 2)}\n`,
);
console.log(`proxy: /query, /products and /login-screen -> ${backendUrl}`);
