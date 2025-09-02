import Fastify  from "fastify"

const app = Fastify()
const PORT = process.env.PORT || 3000

app.get("/", async (_, reply) => {
    console.log(`⚙: endpoint "/" called!`)

    try {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 3000)

        const response = await fetch("http://go-app:4321/hello", { signal: controller.signal });
        const jsonResponse = await response.json()

        clearTimeout(timeout);
    
        console.log(`⚙ (node-app): receive from [go-app]: ${jsonResponse.message}`);

        return reply.status(204)

    } catch (err) {
        console.error(err)

        reply.status(500);
    }
})

app.get("/hello", async (_, reply) => {
    console.log(`⚙: endpoint "/hello" called!`)

    reply.status(200)

    return {
        service: "node-app",
        message: "Hello from Node App!",
        receive: true,
    }
})

app.listen({
    port: PORT,
    host: "0.0.0.0",
}).then(() => {
    console.log(`🚀 App running at PORT: ${PORT}`)
})