package apksig

// SigningCertificateLineage (1:1 AOSP SigningCertificateLineage.java).
//
// Wire format:
//   LE32(version) || LP(nodes)
//   node = LP(signedData) || LE32(flags) || LE32(sigAlgorithmId) || LP(signature)
//
// Each node proves that the parent certificate (the one before it) signed
// the new certificate (this node's signedData = newCert.Raw).

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"fmt"
)

const (
	lineageVersion = 1
	PROOF_OF_ROTATION_ATTR_ID = 0x3ba06f8c
	lineageSigAlgRSAPKCS1SHA256 = 0x0103
)

// LineageNode is one rotation step.
type LineageNode struct {
	SignedData []byte // newCert.Raw (DER)
	Flags      uint32
	SigAlgID   uint32
	Signature  []byte
}

// Lineage is the chain of rotation nodes.
type Lineage struct {
	Nodes []LineageNode
}

// AddRotation appends a node proving oldCert -> newCert (signed by oldKey).
func (l *Lineage) AddRotation(oldCert *x509.Certificate, oldKey *rsa.PrivateKey, newCert *x509.Certificate) error {
	if oldCert == nil || oldKey == nil || newCert == nil {
		return fmt.Errorf("lineage: cert/key required")
	}
	h := sha256.Sum256(newCert.Raw)
	sig, err := rsa.SignPKCS1v15(nil, oldKey, crypto.SHA256, h[:])
	if err != nil {
		return fmt.Errorf("lineage: sign: %w", err)
	}
	l.Nodes = append(l.Nodes, LineageNode{
		SignedData: newCert.Raw,
		SigAlgID:   lineageSigAlgRSAPKCS1SHA256,
		Signature:  sig,
	})
	return nil
}

// Encode serialises the lineage (1:1 AOSP
// V3SigningCertificateLineage.encodeSigningCertificateLineage):
//   LE32(version) || LP(node1) || LP(node2) || ...
func (l *Lineage) Encode() []byte {
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out[:4], lineageVersion)
	for _, n := range l.Nodes {
		out = append(out, lengthPrefixed(encodeSigningCertificateNode(n))...)
	}
	return out
}

// encodeSigningCertificateNode is 1:1 AOSP encodeSigningCertificateNode:
//   LP(signedData) || LE32(flags) || LE32(sigAlgorithmId) || LP(signature)
// where signedData = LP(cert) || LE32(parentSigAlgorithmId), wrapped in LP.
func encodeSigningCertificateNode(n LineageNode) []byte {
	// parentSigAlgorithmId is 0 for the first node; we use 0 for
	// every node that has no parent (the AOSP first node has null
	// parentSigAlgorithm -> 0).
	var parentSigAlg uint32 = 0

	// signedData = LP(cert) || LE32(parentSigAlgID)
	var signedData []byte
	signedData = append(signedData, lengthPrefixed(n.SignedData)...)
	var parentBuf [4]byte
	binary.LittleEndian.PutUint32(parentBuf[:], parentSigAlg)
	signedData = append(signedData, parentBuf[:]...)

	// node = LP(signedData) || LE32(flags) || LE32(sigAlgID) || LP(signature)
	var node []byte
	node = append(node, lengthPrefixed(signedData)...)
	var flagsBuf [4]byte
	binary.LittleEndian.PutUint32(flagsBuf[:], n.Flags)
	node = append(node, flagsBuf[:]...)
	var sigAlgBuf [4]byte
	binary.LittleEndian.PutUint32(sigAlgBuf[:], n.SigAlgID)
	node = append(node, sigAlgBuf[:]...)
	node = append(node, lengthPrefixed(n.Signature)...)
	return node
}

// ToAttr returns the PROOF_OF_ROTATION attribute value (without the outer LP):
//   LE32(attrID) || LE32(len(lineage)) || lineage
// (AOSP generateV3SignerAttribute: payloadSize = 4 + 4 + encoded.length;
//  result.putInt(4 + encoded.length); result.putInt(attrID); result.put(encoded)).
func (l *Lineage) ToAttr() []byte {
	encoded := l.Encode()
	out := make([]byte, 4+4+len(encoded))
	binary.LittleEndian.PutUint32(out[0:4], uint32(4+len(encoded)))
	binary.LittleEndian.PutUint32(out[4:8], PROOF_OF_ROTATION_ATTR_ID)
	copy(out[8:], encoded)
	return out
}

// ParseLineage parses the first rotation node from bytes (MVP; full
// multi-node parsing is left for a follow-up).
func ParseLineage(b []byte) (*Lineage, error) {
	if len(b) < 8 {
		return nil, fmt.Errorf("lineage: too small")
	}
	ver := binary.LittleEndian.Uint32(b[0:4])
	if ver != lineageVersion {
		return nil, fmt.Errorf("lineage: unsupported version %d", ver)
	}
	nodes, _, err := parseLP(b[4:])
	if err != nil {
		return nil, fmt.Errorf("lineage: nodes LP: %w", err)
	}
	node, _, err := parseLP(nodes)
	if err != nil {
		return nil, fmt.Errorf("lineage: node: %w", err)
	}
	return &Lineage{Nodes: []LineageNode{{SignedData: node}}}, nil
}

func parseLP(b []byte) ([]byte, []byte, error) {
	if len(b) < 4 {
		return nil, b, fmt.Errorf("lineage: LP too small")
	}
	n := int(binary.LittleEndian.Uint32(b[0:4]))
	if len(b) < 4+n {
		return nil, b, fmt.Errorf("lineage: LP body truncated")
	}
	return b[4 : 4+n], b[4+n:], nil
}
