param([ValidateSet('online','offline')]$Mode='online')
$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$env:GOPATH="$pwd\.tools\gopath"
$env:GOCACHE="$pwd\.tools\build"
$env:GOTOOLCHAIN='local'
$env:GOENV='off'
$env:GOWORK='off'
$env:GOTELEMETRY='off'
$env:GOROOT="$pwd\.tools\go"
$env:PATH="$env:GOROOT\bin;$env:PATH"
$archive='go1.27.5.windows-amd64.zip'
$file=".tools/$archive"
[IO.Directory]::CreateDirectory("$pwd/.tools")|Out-Null
if(!(Test-Path $file)){
    if($Mode -eq 'offline'){throw 'Missing Go archive'}
    Invoke-WebRequest "https://go.dev/dl/$archive" -OutFile $file -UseBasicParsing
}
$expected=((Get-Content go.lock | Where-Object {$_.EndsWith("  $archive")}) -split ' ')[0]
if((Get-FileHash $file).Hash -ne $expected){throw 'Go checksum mismatch'}
if(!(Test-Path .tools/go/bin/go.exe)){
    tar.exe -xf $file -C .tools
    if($LASTEXITCODE){throw 'Go extraction failure'}
}
if($Mode -eq 'offline'){$env:GOPROXY='off'}
& ./.tools/go/bin/go.exe version
if($LASTEXITCODE){throw 'Go unavailable'}
