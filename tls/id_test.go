// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tls_test

import (
	"github.com/Carbonfrost/joe-cli-http/tls"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id tls.ID, text string) {
		var actual tls.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDCACertFile", tls.IDCACertFile, "CACertFile"),
		Entry("IDCACertPath", tls.IDCACertPath, "CACertPath"),
		Entry("IDCiphers", tls.IDCiphers, "Ciphers"),
		Entry("IDClientCertFile", tls.IDClientCertFile, "ClientCertFile"),
		Entry("IDCurves", tls.IDCurves, "Curves"),
		Entry("IDInsecureKeyLogFile", tls.IDInsecureKeyLogFile, "InsecureKeyLogFile"),
		Entry("IDInsecureSkipVerify", tls.IDInsecureSkipVerify, "InsecureSkipVerify"),
		Entry("IDKeyFile", tls.IDKeyFile, "KeyFile"),
		Entry("IDListCiphers", tls.IDListCiphers, "ListCiphers"),
		Entry("IDListCurves", tls.IDListCurves, "ListCurves"),
		Entry("IDNextProtos", tls.IDNextProtos, "NextProtos"),
		Entry("IDRandom", tls.IDRandom, "Random"),
		Entry("IDServerName", tls.IDServerName, "ServerName"),
		Entry("IDTime", tls.IDTime, "Time"),
		Entry("IDTLSv1", tls.IDTLSv1, "TLSv1"),
		Entry("IDTLSv1_0", tls.IDTLSv1_0, "TLSv1_0"),
		Entry("IDTLSv1_1", tls.IDTLSv1_1, "TLSv1_1"),
		Entry("IDTLSv1_2", tls.IDTLSv1_2, "TLSv1_2"),
		Entry("IDTLSv1_3", tls.IDTLSv1_3, "TLSv1_3"),
	)
})
