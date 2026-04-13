# 📜 Academic Certificate Verification System  
### Built using Hyperledger Fabric

---

## 📌 Project Overview
This project implements a blockchain-based Academic Certificate Verification System using **Hyperledger Fabric**.  
It ensures secure, tamper-proof, and verifiable certificate storage using blockchain technology.

### 👨‍🎓 Roles:
- **Org1 (University):** Issues certificates
- **Org2 (Companies):** Verifies certificates
- **Org3 (Students concept):** Queries certificates

### 🔐 Key Idea:
Only **certificate hash** is stored on blockchain, not full certificate data, ensuring privacy and integrity.

---

## ⚙️ Technology Stack
- Hyperledger Fabric
- Go Chaincode (Smart Contract)
- Docker & Docker Compose
- Fabric Test Network
- Linux (WSL / Ubuntu)

---

## 📦 Smart Contract Functions

### 1️⃣ IssueCertificate
Used by University to issue a certificate.

```go
IssueCertificate(certID, studentID, hash)
```
✔ Stores certificate on blockchain

✔ Sets status = ACTIVE

### 2️⃣ QueryCertificate

Fetch certificate details from blockchain.
```
QueryCertificate(certID)
```
✔ Returns full certificate data

✔ Used by students and admins

### 3️⃣ VerifyCertificate

Verifies if certificate is valid.
```
VerifyCertificate(certID, hash)
```
✔ Returns true if valid

✔ Returns error if revoked or not found

### 4️⃣ RevokeCertificate

Revokes an issued certificate.
```
RevokeCertificate(certID)
```
✔ Changes status to REVOKED

✔ Certificate becomes invalid

## 🚀 Setup Instructions
### Step 1: Start Fabric Network
```cd fabric-samples/test-network
./network.sh up createChannel
```
### Step 2: Deploy Chaincode
```./network.sh deployCC \
-ccn certcc \
-ccp ../certificate-chaincode \
-ccl go
```
### Step 3: Issue Certificate
```
peer chaincode invoke \
-o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n certcc \
--peerAddresses localhost:7051 \
--tlsRootCertFiles $CORE_PEER_TLS_ROOTCERT_FILE \
--peerAddresses localhost:9051 \
--tlsRootCertFiles $PWD/organizations/peerOrganizations/org2.example.com/tlsca/tlsca.org2.example.com-cert.pem \
-c '{"function":"IssueCertificate","Args":["cert1","student1","hash123"]}'
```
### Step 4: Query Certificate
```
peer chaincode query \
-C mychannel -n certcc \
-c '{"Args":["QueryCertificate","cert1"]}'
```
### Step 5: Verify Certificate
```
peer chaincode query \
-C mychannel -n certcc \
-c '{"Args":["VerifyCertificate","cert1","hash123"]}'
```
### Step 6: Revoke Certificate
```
peer chaincode invoke \
-o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls --cafile $ORDERER_CA \
-C mychannel -n certcc \
--peerAddresses localhost:7051 \
--tlsRootCertFiles $CORE_PEER_TLS_ROOTCERT_FILE \
--peerAddresses localhost:9051 \
--tlsRootCertFiles $PWD/organizations/peerOrganizations/org2.example.com/tlsca/tlsca.org2.example.com-cert.pem \
-c '{"function":"RevokeCertificate","Args":["cert1"]}'
```
## 📊 Expected Output

✔ University issues certificate successfully

✔ Students can query certificate

✔ Companies verify certificate validity

✔ Revoked certificate returns "invalid" or "revoked"

## 📁 Project Structure
```
certificate-chaincode/
│── chaincode.go
│── go.mod
│── go.sum
│── vendor/ (ignored in git)
│── README.md
```
## 🔐 Security Features
Only hash stored on blockchain

Prevents certificate tampering

Revocation system included

Transparent verification

##  GitHub Repository
```

https://github.com/ankur-jat0009/Academic-Certificate-Verification-System

```
