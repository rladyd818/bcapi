#!/bin/bash

source scripts/utils.sh

function createOrg() {
  ORG=$1
  ORG_PORT=$2

  infoln "Enrolling the CA admin"
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/tlscacerts
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/tlsca
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/ca
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users
  mkdir -p ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/User1@${ORG}.fabric.reappay.net

  export FABRIC_CA_CLIENT_HOME=${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/

  set -x
  #fabric-ca-client enroll -u https://admin:adminpw@10-0-1-4.sslip.io:7054 --caname ca-org1 --csr.hosts 'localhost,org1,*.10-0-1-4.sslip.io' --tls.certfiles ${PWD}/organizations/fabric-ca/org1/tls-cert.pem
  fabric-ca-client enroll -u https://admin:adminpw@fabric.reappay.net:${ORG_PORT} --caname ca.${ORG} --csr.hosts 'localhost, ${ORG}, *.fabric.reappay.net' --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  echo 'NodeOUs:
  Enable: true
  ClientOUIdentifier:
    Certificate: cacerts/localhost-${ORG_PORT}-ca-${ORG}-fabric-reappay-net.pem
    OrganizationalUnitIdentifier: client
  PeerOUIdentifier:
    Certificate: cacerts/localhost-${ORG_PORT}-ca-${ORG}-fabric-reappay-net.pem
    OrganizationalUnitIdentifier: peer
  AdminOUIdentifier:
    Certificate: cacerts/localhost-${ORG_PORT}-ca-${ORG}-fabric-reappay-net.pem
    OrganizationalUnitIdentifier: admin
  OrdererOUIdentifier:
    Certificate: cacerts/localhost-${ORG_PORT}-ca-${ORG}-fabric-reappay-net.pem
    OrganizationalUnitIdentifier: orderer' >${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/config.yaml

  infoln "Registering peer0"
  set -x
  fabric-ca-client register --caname ca.${ORG}.fabric.reappay.net --csr.hosts peer0.${ORG}.fabric.reappay.net --id.name peer0 --id.secret peer0pw --id.type peer --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  infoln "Registering user"
  set -x
  fabric-ca-client register --caname ca.${ORG}.fabric.reappay.net --csr.hosts peer0.${ORG}.fabric.reappay.net --id.name user1 --id.secret user1pw --id.type client --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  infoln "Registering the org admin"
  set -x
  fabric-ca-client register --caname ca.${ORG}.fabric.reappay.net --csr.hosts peer0.${ORG}.fabric.reappay.net --id.name ${ORG}admin --id.secret ${ORG}adminpw --id.type admin --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  infoln "Generating the peer0 msp"
  set -x
  fabric-ca-client enroll -u https://peer0:peer0pw@localhost:${ORG_PORT} --csr.hosts peer0.${ORG}.fabric.reappay.net --caname ca.${ORG}.fabric.reappay.net -M ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/msp --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/config.yaml ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/msp/config.yaml

  infoln "Generating the peer0-tls certificates"
  set -x
  fabric-ca-client enroll -u https://peer0:peer0pw@localhost:${ORG_PORT} --csr.hosts peer0.${ORG}.fabric.reappay.net --caname ca.${ORG}.fabric.reappay.net -M ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls --enrollment.profile tls --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/tlscacerts/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/ca.crt
  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/signcerts/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/server.crt
  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/keystore/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/server.key

  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/tlscacerts/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/tlscacerts/ca.crt
  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/tls/tlscacerts/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/tlsca/tlsca.${ORG}.fabric.reappay.net-cert.pem
  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/peers/peer0.${ORG}.fabric.reappay.net/msp/cacerts/* ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/ca/ca.${ORG}.fabric.reappay.net-cert.pem

  # User/Admin MSP Create
  infoln "Generating the user msp"
  set -x
  fabric-ca-client enroll -u https://user1:user1pw@localhost:${ORG_PORT} --csr.hosts peer0.${ORG}.fabric.reappay.net --caname ca.${ORG}.fabric.reappay.net -M ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/User1@${ORG}.fabric.reappay.net/msp --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/config.yaml ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/User1@${ORG}.fabric.reappay.net/msp/config.yaml

  mkdir -p organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/Admin@${ORG}.fabric.reappay.net

  infoln "Generating the org admin msp"
  set -x
  fabric-ca-client enroll -u https://${ORG}admin:${ORG}adminpw@localhost:${ORG_PORT} --csr.hosts peer0.${ORG}.fabric.reappay.net --caname ca.${ORG}.fabric.reappay.net -M ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/Admin@${ORG}.fabric.reappay.net/msp --tls.certfiles ${PWD}/organizations/fabric-ca/${ORG}/tls-cert.pem
  { set +x; } 2>/dev/null

  cp ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/msp/config.yaml ${PWD}/organizations/peerOrganizations/${ORG}.fabric.reappay.net/users/Admin@${ORG}.fabric.reappay.net/msp/config.yaml
}
