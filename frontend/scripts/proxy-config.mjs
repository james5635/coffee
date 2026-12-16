// Generates proxy.conf.generated.json for the Angular dev server from the
// environment, so the dev proxy follows BACKEND_URL instead of a hardcoded
// host. Runs automatically via the npm "prestart" script.
import { writeFileSync } from 'node:fs';

const backendUrl = process.env.BACKEND_URL || 'http://127.0.0.1:8030';
const productsUrl = process.env.PRODUCTS_URL || 'http://127.0.0.1:8333';

const proxy = {
  '/query': {
    target: backendUrl,
    changeOrigin: true,
    secure: false,
  },
  '/products': {
    target: productsUrl,
    changeOrigin: true,
    secure: false,
    pathRewrite: {
      '^/products': '/my-bucket/products',
    },
  },
};

writeFileSync(
  new URL('../proxy.conf.generated.json', import.meta.url),
  `${JSON.stringify(proxy, null, 2)}\n`,
);
console.log(`proxy: /query -> ${backendUrl}, /products -> ${productsUrl}`);
