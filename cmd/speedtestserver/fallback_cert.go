package main

// V21 differential fallback-certificate parity (2026-12-15). The official
// OoklaServer binary's self-signed fallback certificate is, byte-shape wise:
//   X.509 version 1 (no extensions block), serial 1,
//   sha1WithRSAEncryption, RSA 2048, subject == issuer
//   "C=US, O=OoklaServer, CN=localhost", no Subject Alternative Names,
//   NotBefore = daemon boot, NotAfter = boot + 2 years
// (openssl x509 -text of the 2.11.5.2 lab fallback, F6/F6b evidence).
// Go's crypto/x509 can only emit v3 certificates, so the DER is assembled
// here directly: a v1 TBSCertificate (serialNumber, signature, issuer,
// validity, subject, subjectPublicKeyInfo — no version, no extensions)
// signed with SHA-1/RSASSA-PKCS1-v1_5.

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/asn1"
	"math/big"
	"time"
)

var (
	oidSHA1WithRSAEncryption = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 5}
	oidRSAEncryption         = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
	oidCountryName           = asn1.ObjectIdentifier{2, 5, 4, 6}
	oidOrganizationName      = asn1.ObjectIdentifier{2, 5, 4, 10}
	oidCommonName            = asn1.ObjectIdentifier{2, 5, 4, 3}
)

type legacyAlgorithmIdentifier struct {
	Algorithm  asn1.ObjectIdentifier
	Parameters asn1.RawValue `asn1:"optional"`
}

type legacyValidity struct {
	NotBefore time.Time `asn1:"utctime"`
	NotAfter  time.Time `asn1:"utctime"`
}

type legacyTBSCertificate struct {
	SerialNumber *big.Int
	Signature    legacyAlgorithmIdentifier
	Issuer       asn1.RawValue
	Validity     legacyValidity
	Subject      asn1.RawValue
	SubjectPK    asn1.RawValue
}

func legacyNameDER() ([]byte, error) {
	// RDNSequence: SEQUENCE { SET { SEQUENCE { OID, PrintableString } }, ... }
	type atvAndValue struct {
		Type  asn1.ObjectIdentifier
		Value string `asn1:"printableString"`
	}
	var seq []byte
	for _, av := range []struct {
		oid asn1.ObjectIdentifier
		v   string
	}{
		{oidCountryName, "US"},
		{oidOrganizationName, "OoklaServer"},
		{oidCommonName, "localhost"},
	} {
		atv, err := asn1.Marshal(atvAndValue{Type: av.oid, Value: av.v})
		if err != nil {
			return nil, err
		}
		// SET OF (the single ATV)
		set := asn1.RawValue{Tag: asn1.TagSet, IsCompound: true, Bytes: atv}
		s, err := asn1.Marshal(set)
		if err != nil {
			return nil, err
		}
		seq = append(seq, s...)
	}
	// the outer SEQUENCE carries the concatenated SETs as its content
	name := asn1.RawValue{Tag: asn1.TagSequence, IsCompound: true, Bytes: seq}
	return asn1.Marshal(name)
}

func legacySPKIDER(pub *rsa.PublicKey) ([]byte, error) {
	// SubjectPublicKeyInfo ::= SEQUENCE { algorithm, BIT STRING (RSAPublicKey) }
	type legacyRSAPublicKey struct {
		N *big.Int
		E int
	}
	rsaPub, err := asn1.Marshal(legacyRSAPublicKey{N: pub.N, E: pub.E})
	if err != nil {
		return nil, err
	}
	type spki struct {
		Algorithm legacyAlgorithmIdentifier
		PublicKey asn1.BitString
	}
	// the RSA AlgorithmIdentifier carries explicit NULL parameters (Go's
	// x509 parser rejects a parameterless rsaEncryption)
	nullParams := asn1.RawValue{Tag: asn1.TagNull, IsCompound: false}
	return asn1.Marshal(spki{
		Algorithm: legacyAlgorithmIdentifier{Algorithm: oidRSAEncryption, Parameters: nullParams},
		PublicKey: asn1.BitString{Bytes: rsaPub, BitLength: len(rsaPub) * 8},
	})
}

// officialFallbackCert builds the official-parity self-signed fallback
// certificate (v1, sha1WithRSA, serial 1, C=US/O=OoklaServer/CN=localhost,
// 2048-bit RSA, two-year validity, no extensions).
func officialFallbackCert() (der []byte, key *rsa.PrivateKey, err error) {
	key, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	name, err := legacyNameDER()
	if err != nil {
		return nil, nil, err
	}
	spk, err := legacySPKIDER(&key.PublicKey)
	if err != nil {
		return nil, nil, err
	}
	now := time.Now().UTC()
	tbs := legacyTBSCertificate{
		SerialNumber: big.NewInt(1),
		Signature:    legacyAlgorithmIdentifier{Algorithm: oidSHA1WithRSAEncryption, Parameters: asn1.RawValue{Tag: asn1.TagNull}},
		Issuer:       asn1.RawValue{FullBytes: name},
		Validity:     legacyValidity{NotBefore: now, NotAfter: now.Add(2 * 365 * 24 * time.Hour)},
		Subject:      asn1.RawValue{FullBytes: name},
		SubjectPK:    asn1.RawValue{FullBytes: spk},
	}
	tbsDER, err := asn1.Marshal(tbs)
	if err != nil {
		return nil, nil, err
	}
	digest := sha1.Sum(tbsDER)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA1, digest[:])
	if err != nil {
		return nil, nil, err
	}
	type certificate struct {
		TBS       asn1.RawValue
		Algorithm legacyAlgorithmIdentifier
		Signature asn1.BitString
	}
	cert, err := asn1.Marshal(certificate{
		TBS:       asn1.RawValue{FullBytes: tbsDER},
		Algorithm: legacyAlgorithmIdentifier{Algorithm: oidSHA1WithRSAEncryption, Parameters: asn1.RawValue{Tag: asn1.TagNull}},
		Signature: asn1.BitString{Bytes: sig, BitLength: len(sig) * 8},
	})
	if err != nil {
		return nil, nil, err
	}
	if _, err := x509.ParseCertificate(cert); err != nil {
		return nil, nil, err
	}
	return cert, key, nil
}
