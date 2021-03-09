package main

import (
	"encoding/json"
	"example.local/quay/internal/trade"
	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/cid"
	"github.com/hyperledger/fabric-chaincode-go/v2/shim"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
)

type contract struct{}
type state struct{ shim.ChaincodeStubInterface }

func (s state) Get(k string) ([]byte, error)                     { return s.GetState(k) }
func (s state) Put(k string, b []byte) error                     { return s.PutState(k, b) }
func (contract) Init(shim.ChaincodeStubInterface) *peer.Response { return shim.Success(nil) }
func member(msp, actor string) bool {
	switch actor {
	case "issuer":
		return msp == "IssuerMSP"
	case "adviser":
		return msp == "AdviserMSP"
	case "carrier", "importer", "exporter":
		return msp == "TradeMSP"
	}
	return false
}
func (contract) Invoke(s shim.ChaincodeStubInterface) *peer.Response {
	msp, e := cid.GetMSPID(s)
	if e != nil {
		return shim.Error("missing member")
	}
	a, ok, e := cid.GetAttributeValue(s, "quayActor")
	if !ok || e != nil || !member(msp, a) {
		return shim.Error("unauthorized")
	}
	fn, args := s.GetFunctionAndParameters()
	if fn != "Apply" || len(args) != 1 || len(args[0]) > 4096 {
		return shim.Error("bad arguments")
	}
	c, e := trade.Parse([]byte(args[0]))
	if e != nil {
		return shim.Error("bad command")
	}
	r, e := trade.Apply(state{s}, a, c)
	if e != nil {
		return shim.Error("rejected")
	}
	data, _ := json.Marshal(r)
	return shim.Success(data)
}
func main() {
	if shim.Start(contract{}) != nil {
		panic("chaincode unavailable")
	}
}
