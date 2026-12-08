// Copyright 2015 Muir Manders.  All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package goftp

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

func TestErrorUnwrapsToItsCause(t *testing.T) {
	cause := x509.HostnameError{Host: "example.com"}
	err := fmt.Errorf("connect: %w", ftpError{err: cause})

	var got x509.HostnameError
	if !errors.As(err, &got) || got.Host != "example.com" {
		t.Errorf("errors.As did not reach the cause in %v", err)
	}
}

func TestErrorFromAReplyUnwrapsToNothing(t *testing.T) {
	if errors.Unwrap(ftpError{code: 530, msg: "Login incorrect."}) != nil {
		t.Error("an error built from a server reply has no cause to unwrap")
	}
}

// The certificate is checked while the first command after AUTH TLS is
// written, so the failure passes through the error that writing returns.
func TestExplicitTLSFailureUnwrapsToTheCertificateError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		fmt.Fprint(c, "220 ready\r\n")
		line, _ := bufio.NewReader(c).ReadString('\n')
		if !strings.HasPrefix(line, "AUTH TLS") {
			return
		}
		fmt.Fprint(c, "234 proceed\r\n")
		tc := tls.Server(c, selfSigned(t))
		tc.Handshake()
		tc.Close()
	}()

	config := Config{
		User:      "u",
		Password:  "p",
		Timeout:   5 * time.Second,
		TLSConfig: &tls.Config{ServerName: "127.0.0.1"},
	}
	client, err := DialConfig(config, ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	_, err = client.Getwd()
	var untrusted x509.UnknownAuthorityError
	if !errors.As(err, &untrusted) {
		t.Errorf("Getwd error = %v, want one that unwraps to x509.UnknownAuthorityError", err)
	}
}

func selfSigned(t *testing.T) *tls.Config {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Error(err)
		return nil
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Error(err)
		return nil
	}
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
}
