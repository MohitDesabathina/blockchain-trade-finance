param([ValidateSet('online','offline')]$Mode='online')
$ErrorActionPreference='Stop'
. "$PSScriptRoot/node.ps1" $Mode
. "$PSScriptRoot/bootstrap.ps1" $Mode
if($Mode -eq 'offline'){$env:npm_config_offline='true'}
if(Test-Path node_modules){npm.cmd ls --all --offline | Out-Null}else{npm.cmd ci --ignore-scripts --no-audit --no-fund}
if($LASTEXITCODE){throw 'Dependency setup failed'}
node scripts/build.mjs
if($LASTEXITCODE){throw 'UI build failed'}
go.exe mod download
if($LASTEXITCODE){throw 'Missing Go modules'}
go.exe mod verify
if($LASTEXITCODE){throw 'Go module mismatch'}
go.exe build -o .runtime/quay.exe ./cmd/server
if($LASTEXITCODE){throw 'Server build failed'}
go.exe test -run '^$' ./...
if($LASTEXITCODE){throw 'Test build failed'}
