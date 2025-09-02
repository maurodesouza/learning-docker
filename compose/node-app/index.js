import Fastify  from "fastify"

const app = Fastify()
const PORT = process.env.PORT || 3000

app.get("/", async (_, reply) => {
    console.log(`⚙: endpoint "/" called!`)

    try {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 3000)

        const serviceHost = process.env.SERVICE_HOST
        const servicePort = process.env.SERVICE_PORT

        const response = await fetch(`http://${serviceHost}:${servicePort}/hello`, { signal: controller.signal });
        const jsonResponse = await response.json()

        clearTimeout(timeout);

        console.log(`⚙ (node-app): receive from [go-app]: ${jsonResponse.message}`);

        reply.status(204).send()
    } catch (err) {
        console.error(err)

        reply.status(500).send();
    }
})

app.get("/hello", async (_, reply) => {
    console.log(`⚙: endpoint "/hello" called!`)

    reply.status(200).send({
        service: "node-app",
        message: process.env.MESSAGE,
        received: true,
    })
})

app.get("/ping", async (_, reply) => {
    console.log(`⚙: endpoint "/ping" called!`)

    reply.status(204).send()
})

app.listen({
    port: PORT,
    host: "0.0.0.0",
}).then(() => {
    console.log(`🚀 App running at PORT: ${PORT}`)
})
