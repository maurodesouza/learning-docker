import Fastify  from "fastify"

const app = Fastify()
const PORT = process.env.PORT || 3000

app.get("/", async () => {
    console.log(`⚙: endpoint "/" called!`)

    return process.env.MESSAGE || "Hello World!"
})

app.listen({
    port: PORT,
    host: "0.0.0.0",
}).then(() => {
    console.log(`🚀 App running at PORT: ${PORT}`)
})