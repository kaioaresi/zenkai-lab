const major = Number(process.versions.node.split('.')[0])
const npmVersion = process.env.npm_config_user_agent?.match(/npm\/(\d+\.\d+\.\d+)/)?.[1]

if (major !== 24 && major !== 26) {
  console.error(`Node.js 24 LTS required for the official path; Node.js 26 Current is accepted for compatibility testing; found ${process.versions.node}`)
  process.exit(1)
}

if (npmVersion) {
  const npmMajor = Number(npmVersion.split('.')[0])
  if (npmMajor < 10 || npmMajor > 11) {
    console.error(`npm 10–11 required; found ${npmVersion}`)
    process.exit(1)
  }
}

console.log(`Environment OK: Node.js ${process.versions.node}; npm ${npmVersion ?? 'not detected outside npm run'}`)
