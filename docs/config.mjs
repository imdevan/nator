const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg" : "http://localhost:4321",
  basePath: isProduction ? "/go-cli-simple" : "/",
  github: "https://github.com/imdevan/go-cli-simple/",
  githubDocs: "https://github.com/imdevan/go-cli-simple/",
  title: "go-cli-simple",
  description: "A simple generic CLI tool template built with Go, Cobra, and Bubble Tea. This simple provides a foundation for building interactive command-line applications with a clean architecture and modern UI components.",
}
