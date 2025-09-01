ARG NODE_VERSION=22.19.0

# Full Image
#FROM node:${NODE_VERSION}

# Thinner Image
FROM node:${NODE_VERSION}-alpine

# Thinner Image
#FROM node:${NODE_VERSION}-slim 

# With Alpine
RUN apk add --no-cache curl shadow

# With Slim
# RUN apk update && \
#    apt-get install any-lib && \
#    rm -rf /var/lib/apt/lists/*

ENV PORT=5050
ENV MESSAGE="Hello Docker!"

WORKDIR /app

COPY package.json ./

RUN yarn install

COPY . .

RUN useradd -m user
USER user

HEALTHCHECK \
    --interval=10s \
    --timeout=5s \
    --start-period=5s \
    --retries=3 \
    CMD ["sh", "-c", "curl -f http://localhost:$PORT"]

CMD ["node", "index.js"]
