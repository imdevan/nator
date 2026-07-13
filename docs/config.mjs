const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg" : "http://localhost:4321",
  basePath: isProduction ? "/nator" : "/",
  github: "https://github.com/imdevan/nator/",
  githubDocs: "https://github.com/imdevan/nator/",
  title: "nator",
  description: "A simple cli to create tmuxinator yml files for your current tmux session",
}
