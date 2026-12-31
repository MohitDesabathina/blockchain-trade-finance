> **Historical development log.** Checkpoints, pending tasks and artifact paths refer to the local builds described below. Files mentioned here may be absent from this checkout. See the [README](README.md) for usage instructions and notes on reconstructed dates.

# 09 · Building

Read approval row and portfolio, verified the absence of an existing project, checked the three reference products and self-reviewed the specification. Reuse the pinned platform tooling from 07 with separate local caches. No prior app test results apply.

## Domain checkpoint

Go module download from isolated cache, go mod verify, npm ci --offline and npm audit --json exited 0. go test -count=1 -v ./... exited 0 for TestPaths (clean, waive and reject subtests) and TestInvalid. Go rules check holder, stable quantity, separate banks, versions, replay, malformed commands and exact cents.

## Integrated trade simulator

go test -count=1 -v ./... exited 0 for six top-level tests including MSP membership, competing bill assignment after an injected failure, rejected corrupt storage, competing process, abrupt exit and retry. Added HTTP routing and TestAPI for origins, roles, malformed and oversized input, duplicate requests and history. go test -count=1 ./... exited 0 with seven tests. go run ./cmd/measure exited 0 with 8,500 transitions. Go vulnerability scan v1.11.0 JSON exited 0 with no function-level findings. npm audit reported zero.

setup.bat offline exited 0. verify.bat full exited 2 after Go tests, vet and Chrome passed. BLOCKED Fabric verification. Missing docker, peer. Dedicated network, two-bank endorsement enforcement and commit checks outstanding. No Docker Desktop binary, Podman or orderer found. scripts/network.mjs is a blocking prerequisite check only. node scripts/browser.mjs exited 0 after adding print emulation. Inspected waiver, settlement, mobile and print screenshots from browser-nKu5fZ. macOS unverified.

## Next action

Run scripts/release.ps1 -Online and capture evidence adjacent to the ZIP. Live Fabric verification requires an isolated test network and integration tests.
