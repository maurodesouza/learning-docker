ARG NODE_VERSION=22.19.0
FROM node:${NODE_VERSION}-alpine

WORKDIR /app

COPY package.json ./

RUN yarn install

COPY . .

ENTRYPOINT ["node",  "--watch", "src/index.js"]

EXPOSE 8080
