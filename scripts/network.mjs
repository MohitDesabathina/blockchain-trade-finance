import {spawnSync} from 'node:child_process'
const missing=['docker','peer'].filter(cmd=>spawnSync(cmd,[cmd==='docker'?'--version':'version'],{windowsHide:true,timeout:10000}).status!==0)
console.error('BLOCKED Fabric verification. '+(missing.length?'Missing '+missing.join(', ')+'. ':'')+'Dedicated network, two-bank endorsement enforcement and commit checks outstanding.')
process.exitCode=2
