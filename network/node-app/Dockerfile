# ===== Build Stage =====
ARG NODE_VERSION=22.19.0

FROM node:${NODE_VERSION}-alpine as builder

WORKDIR /app

COPY package.json ./

RUN yarn install --frozen-lockfile

COPY . . 

# ===== Production Stage =====

FROM node:${NODE_VERSION}-alpine
WORKDIR /app

COPY --from=builder /app ./

ENV PORT=5050

ENTRYPOINT ["node", "index.js"]
