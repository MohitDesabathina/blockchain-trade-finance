package main

import "testing"

func TestMembership(t *testing.T) {
	for _, msp := range []string{"TradeMSP", "IssuerMSP", "AdviserMSP", "other"} {
		for role, want := range map[string]string{"issuer": "IssuerMSP", "adviser": "AdviserMSP", "exporter": "TradeMSP", "carrier": "TradeMSP", "importer": "TradeMSP", "admin": ""} {
			if member(msp, role) != (msp == want) {
				t.Fatal(msp, role)
			}
		}
	}
}
