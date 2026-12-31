# Quay · Trade Finance

Follow a simulated letter of credit from application to settlement. The Go state machine checks the actor and document holder at each step. A discrepancy sends the decision back to the importer for waiver or rejection.

[Implementation](internal/trade/trade.go) · [Tests](internal/trade/trade_test.go) · [Specification](SPEC.md) · [Screenshot](docs/report.png) · [CI runs](https://github.com/MohitDesabathina/blockchain-trade-finance/actions/workflows/ci.yml)

[Regression test](https://github.com/MohitDesabathina/blockchain-trade-finance/blob/22c8be00c7d1f199bd69f7ec787b58f265dd9b58/internal/trade/trade_test.go#L12) · Compare the approval path for clean documents with the waiver and rejection paths for discrepancies.

> **Project history.** The [specification dated January 1, 2021](https://github.com/MohitDesabathina/blockchain-trade-finance/blob/e926cd084efbe6d6ae82080ae12caafddaf3c43e/SPEC.md#L3) discusses a 2024 acquisition. Commit dates include reconstructed milestones. Published on GitHub in December 2026. [Development notes](STATUS.md) explain the dates and the scope of the tests.

Search by trade or bill reference and use **My actions** for the selected role.
The discrepancies queue totals the face value of the matching credits in synthetic cents.
It does not estimate losses. A waiver preserves the original variance in the printed report.
Rejection requires confirmation. The local desk replays each history against the transition
rules and checks bill ownership before displaying it. Consistency checks cannot detect
complete replacement of a local demo ledger.

Synthetic trade finance simulator. Local role simulation only. See SPEC.md.

Windows x64 setup uses setup.bat online then run.bat and http://127.0.0.1:8791/. Stop with Ctrl+C. verify.bat fast runs Go tests, lite adds vet and Chrome and full reports the Fabric blocker. macOS counterparts use sh setup.sh online, sh run.sh and sh verify.sh lite. macOS runtime unverified. For offline setup put platform-matching distribution archives in .tools and copy .tools/npm/_cacache and .tools/gopath/pkg/mod/cache/download from a verified matching platform to the same paths under a clean copy. Use offline instead of online.

As importer create a request. Switch roles according to the next-action hint. Issue, confirm, ship and present. Try the default 98 units against 100 expected, waive the discrepancy and obtain both approvals. Settle with the issuing bank and print the report. Rejection is terminal. All local roles can view all synthetic trades, and anyone with local access can simulate those roles. The bbolt file .runtime/quay.db stores the demo. Data is local and unencrypted.

cmd/chaincode shares internal/trade with the local API. The Fabric transaction Apply expects one JSON command. The quayActor certificate attribute must match its organization. Apply endorsement.txt as the chaincode definition policy on an isolated lab channel. Actual policy installation, enforcement and ordering remain unverified. The UI uses only the local ledger.

TestPaths and TestInvalid cover transitions. TestMembership checks actor mapping. TestBill, TestRecovery and TestCorrupt cover durable storage. TestAPI and scripts/browser.mjs cover HTTP and keyboard workflows. docs holds screenshots, scans and benchmark observations. Windows release checks use PowerShell 7 scripts/release.ps1 -Online. No real shipments, banking activity or document transfers.
