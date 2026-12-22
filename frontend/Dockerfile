# Multi-stage build: produce the Angular SSR bundle, then serve it with Node.
# CMD is overridden by compose.yaml's `npm start` for local development.
FROM node:22-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM node:22-alpine AS runtime

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --omit=dev && npm cache clean --force

COPY --from=build --chown=node:node /app/dist/frontend ./dist/frontend

ENV NODE_ENV=production \
    PORT=4000

USER node
EXPOSE 4000

CMD ["node", "dist/frontend/server/server.mjs"]
