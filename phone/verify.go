// SPDX-FileCopyrightText: © 2026 Kauto Huopio OH2LFM
// SPDX-License-Identifier: GPL-2.0-or-later

package phone

import (
	"crypto/tls"
	"crypto/x509"
)

// verifyOptions are those that crypto/tls itself uses for a server.
func verifyOptions(cs tls.ConnectionState) x509.VerifyOptions {
	opts := x509.VerifyOptions{DNSName: cs.ServerName, Intermediates: x509.NewCertPool()}
	for _, cert := range cs.PeerCertificates[1:] {
		opts.Intermediates.AddCert(cert)
	}
	return opts
}
