# Runtime-only image. Jenkins runs `task build` before `task deploy`, producing
# dist/frontend copied here; no Angular build happens in Docker.
FROM node:26-alpine

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --omit=dev && npm cache clean --force

COPY dist/frontend ./dist/frontend

ENV NODE_ENV=production \
    PORT=4000

USER node
EXPOSE 4000

CMD ["node", "dist/frontend/server/server.mjs"]
