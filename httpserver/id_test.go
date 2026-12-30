// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package httpserver_test

import (
	"github.com/Carbonfrost/joe-cli-http/httpserver"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id httpserver.ID, text string) {
		var actual httpserver.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDAccessLog", httpserver.IDAccessLog, "AccessLog"),
		Entry("IDAddr", httpserver.IDAddr, "Addr"),
		Entry("IDHideDirectoryListings", httpserver.IDHideDirectoryListings, "HideDirectoryListings"),
		Entry("IDHostname", httpserver.IDHostname, "Hostname"),
		Entry("IDIdleTimeout", httpserver.IDIdleTimeout, "IdleTimeout"),
		Entry("IDMaxHeaderBytes", httpserver.IDMaxHeaderBytes, "MaxHeaderBytes"),
		Entry("IDOpenInBrowser", httpserver.IDOpenInBrowser, "OpenInBrowser"),
		Entry("IDPort", httpserver.IDPort, "Port"),
		Entry("IDReadHeaderTimeout", httpserver.IDReadHeaderTimeout, "ReadHeaderTimeout"),
		Entry("IDReadTimeout", httpserver.IDReadTimeout, "ReadTimeout"),
		Entry("IDServerHeader", httpserver.IDServerHeader, "ServerHeader"),
		Entry("IDStaticDirectory", httpserver.IDStaticDirectory, "StaticDirectory"),
		Entry("IDTLSCertFile", httpserver.IDTLSCertFile, "TLSCertFile"),
		Entry("IDTLSKeyFile", httpserver.IDTLSKeyFile, "TLSKeyFile"),
		Entry("IDWriteTimeout", httpserver.IDWriteTimeout, "WriteTimeout"),
	)

})
