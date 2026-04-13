package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

type Certificate struct {
	CertID    string `json:"certID"`
	StudentID string `json:"studentID"`
	Hash      string `json:"hash"`
	Status    string `json:"status"`
}

// ISSUE CERTIFICATE
func (s *SmartContract) IssueCertificate(ctx contractapi.TransactionContextInterface, certID, studentID, hash string) error {

	cert := Certificate{
		CertID:    certID,
		StudentID: studentID,
		Hash:      hash,
		Status:    "ACTIVE",
	}

	certJSON, _ := json.Marshal(cert)
	return ctx.GetStub().PutState(certID, certJSON)
}
func (s *SmartContract) VerifyCertificate(ctx contractapi.TransactionContextInterface, certID, hash string) (bool, error) {

	data, err := ctx.GetStub().GetState(certID)
	if err != nil || data == nil {
		return false, fmt.Errorf("certificate not found")
	}

	var cert Certificate
	_ = json.Unmarshal(data, &cert)

	if cert.Status != "ACTIVE" {
		return false, fmt.Errorf("certificate revoked")
	}

	if cert.Hash != hash {
		return false, fmt.Errorf("invalid certificate")
	}

	return true, nil
}
// QUERY CERTIFICATE
func (s *SmartContract) QueryCertificate(ctx contractapi.TransactionContextInterface, certID string) (*Certificate, error) {

	data, err := ctx.GetStub().GetState(certID)
	if err != nil || data == nil {
		return nil, fmt.Errorf("certificate not found")
	}

	var cert Certificate
	_ = json.Unmarshal(data, &cert)

	return &cert, nil
}
// REVOKE CERTIFICATE
func (s *SmartContract) RevokeCertificate(ctx contractapi.TransactionContextInterface, certID string) error {

	data, err := ctx.GetStub().GetState(certID)
	if err != nil || data == nil {
		return fmt.Errorf("certificate not found")
	}

	var cert Certificate
	_ = json.Unmarshal(data, &cert)

	cert.Status = "REVOKED"

	updated, _ := json.Marshal(cert)
	return ctx.GetStub().PutState(certID, updated)
}
func main() {

	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		fmt.Printf("Error creating certificate chaincode: %s", err.Error())
		return
	}

	if err := chaincode.Start(); err != nil {
		fmt.Printf("Error starting certificate chaincode: %s", err.Error())
	}
}
