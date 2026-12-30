// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package httpclient_test

import (
	"github.com/Carbonfrost/joe-cli-http/httpclient"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id httpclient.ID, text string) {
		var actual httpclient.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDAuth", httpclient.IDAuth, "Auth"),
		Entry("IDBaseURL", httpclient.IDBaseURL, "BaseURL"),
		Entry("IDBasicAuth", httpclient.IDBasicAuth, "BasicAuth"),
		Entry("IDBody", httpclient.IDBody, "Body"),
		Entry("IDBodyContent", httpclient.IDBodyContent, "BodyContent"),
		Entry("IDDNSInterface", httpclient.IDDNSInterface, "DNSInterface"),
		Entry("IDDownload", httpclient.IDDownload, "Download"),
		Entry("IDFailFast", httpclient.IDFailFast, "FailFast"),
		Entry("IDFillValue", httpclient.IDFillValue, "FillValue"),
		Entry("IDFollowRedirects", httpclient.IDFollowRedirects, "FollowRedirects"),
		Entry("IDHeader", httpclient.IDHeader, "Header"),
		Entry("IDIncludeResponseHeaders", httpclient.IDIncludeResponseHeaders, "IncludeResponseHeaders"),
		Entry("IDIntegrity", httpclient.IDIntegrity, "Integrity"),
		Entry("IDJSON", httpclient.IDJSON, "JSON"),
		Entry("IDJSONContent", httpclient.IDJSONContent, "JSONContent"),
		Entry("IDListAuthenticators", httpclient.IDListAuthenticators, "ListAuthenticators"),
		Entry("IDListIntegrityAlgorithms", httpclient.IDListIntegrityAlgorithms, "ListIntegrityAlgorithms"),
		Entry("IDMethod", httpclient.IDMethod, "Method"),
		Entry("IDNoOutput", httpclient.IDNoOutput, "NoOutput"),
		Entry("IDOutputFile", httpclient.IDOutputFile, "OutputFile"),
		Entry("IDPlaintext", httpclient.IDPlaintext, "Plaintext"),
		Entry("IDPreferGo", httpclient.IDPreferGo, "PreferGo"),
		Entry("IDQueryString", httpclient.IDQueryString, "QueryString"),
		Entry("IDRequestID", httpclient.IDRequestID, "RequestID"),
		Entry("IDStrictErrorsDNS", httpclient.IDStrictErrorsDNS, "StrictErrorsDNS"),
		Entry("IDStripComponents", httpclient.IDStripComponents, "StripComponents"),
		Entry("IDTraceLevel", httpclient.IDTraceLevel, "TraceLevel"),
		Entry("IDURITemplateVar", httpclient.IDURITemplateVar, "URITemplateVar"),
		Entry("IDURITemplateVars", httpclient.IDURITemplateVars, "URITemplateVars"),
		Entry("IDURLValue", httpclient.IDURLValue, "URLValue"),
		Entry("IDUser", httpclient.IDUser, "User"),
		Entry("IDUserAgent", httpclient.IDUserAgent, "UserAgent"),
		Entry("IDVerbose", httpclient.IDVerbose, "Verbose"),
		Entry("IDWriteErr", httpclient.IDWriteErr, "WriteErr"),
		Entry("IDWriteOut", httpclient.IDWriteOut, "WriteOut"),
	)

})
