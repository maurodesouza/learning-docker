# ===== Build Stage =====
ARG NODE_VERSION=22.19.0

FROM node:${NODE_VERSION}-alpine as builder

WORKDIR /app

COPY package.json ./

RUN yarn install --frozen-lockfile

# ===== Production Stage =====

FROM node:${NODE_VERSION}-alpine

WORKDIR /app

COPY --from=builder /app ./

RUN apk add --no-cache curl shadow

ENV PORT=5050
ENV MESSAGE="Hello Docker!"

RUN useradd -m user
USER user

HEALTHCHECK \
    --interval=10s \
    --timeout=5s \
    --start-period=5s \
    --retries=3 \
    CMD ["sh", "-c", "curl -f http://localhost:$PORT"]

CMD ["node", "index.js"]
