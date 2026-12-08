// Copyright 2015 Muir Manders.  All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package goftp

import (
	"crypto/x509"
	"errors"
	"fmt"
	"testing"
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
