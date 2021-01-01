# 09 · Quay

Local synthetic letter of credit simulator. No real clients, payments, legal determinations, bank credentials, or production trading. The reference products are workflow context only. Xalts announced its acquisition of Contour in 2024. [Acquisition announcement](https://www.nasdaq.com/press-release/fintech-platform-xalts-to-build-plaid-for-trade-as-it-acquires-contour-network-from) CargoX describes transferable electronic bills of lading. [CargoX](https://cargox.io/electronic-bill-of-lading-software) Reports in 2022 described we.trade's move toward liquidation. [The Block](https://www.theblock.co/news/business/2022-06-05-banks-prepare-to-liquidate-irish-blockchain-venture-independent-ie-says-150204)

## Requirements

1. Synthetic importer opens a request in integer demo cents with expected quantity. Issuer issues, advising bank confirms, carrier creates a unique bill with actual quantity, exporter transfers it to the advising bank. Only the holder can transfer, with no duplicate bill or transfer. A discrepancy blocks both approvals. The importer may waive or reject. Reject closes the trade and returns the document to the exporter.
2. Two distinct banks must approve the same presented document. The issuer settles once, transfers the bill to the importer and creates a report with exact amount, bill, disposition and approvals. Concurrent actions must check a version. Reject mismatched replay, invalid roles, stale versions and missing fields.
3. Share Go domain logic between a transactional bbolt simulator and Go Fabric shim. Map roles from demo headers locally and from issuer, adviser and trade member identities in Fabric. Require both bank peers for endorsements via chaincode policy in addition to business approvals. Actual full verification requires Docker, two-bank policy enforcement and persisted transaction receipts on a real test network.
4. React on loopback. Offer keyboard controls, activity timeline, explicit synthetic roles, discrepancy resolution, and a printable settlement report. No request bodies in logs. Exercise both themes and inspect narrow screenshots. Test crash, contention, rollback, malformed input, offline restart and unsuitable databases.
5. Retain raw observations, hardware and p50/p95/p99 over at least 1,000 populated trades. Target fast checks below 60 seconds. Provide hash-pinned Go, Node, go.sum and npm locks, audited dependencies, Windows and macOS scripts, clean accented paths and deterministic ZIP verification.

## Specification self-review

A bank signature on a proposal is different from a bank's business approval. Require both mechanisms separately. Never let a discrepancy resolution edit the original bill. Preserve waived quantities in final reports. This lab models a single currency, one shipment and no real title transfer. Local role selection provides no authentication.
