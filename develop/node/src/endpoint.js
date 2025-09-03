export async function get() {
    console.log(`⚙: endpoint "/" called!`)

    return process.env.MESSAGE || "Hello World"
}
