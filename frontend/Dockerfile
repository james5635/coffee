# Runtime-only image. Jenkins runs `task build` before `task deploy:api`, producing
# dist/frontend copied here; no Angular build happens in Docker.
FROM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33

WORKDIR /app

RUN npm install -g pnpm@12.23.0

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --prod --frozen-lockfile && pnpm store prune

COPY dist/frontend ./dist/frontend

ENV NODE_ENV=production \
    PORT=4000

USER node
EXPOSE 4000

CMD ["node", "dist/frontend/server/server.mjs"]
