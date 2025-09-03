import Fastify  from "fastify"
import { get } from "./endpoint.js"

const app = Fastify()
const PORT = process.env.PORT || 8080

app.get("/", get)

app.listen({
    port: PORT,
    host: "0.0.0.0",
}).then(() => {
    console.log(`🚀 App running at PORT: ${PORT}`)
})
