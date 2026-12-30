// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket_test

import (
	"github.com/Carbonfrost/joe-cli-http/websocket"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id websocket.ID, text string) {
		var actual websocket.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDBinary", websocket.IDBinary, "Binary"),
		Entry("IDCloseTimeout", websocket.IDCloseTimeout, "CloseTimeout"),
		Entry("IDCompression", websocket.IDCompression, "Compression"),
		Entry("IDHandshakeTimeout", websocket.IDHandshakeTimeout, "HandshakeTimeout"),
		Entry("IDHeader", websocket.IDHeader, "Header"),
		Entry("IDInput", websocket.IDInput, "Input"),
		Entry("IDMessage", websocket.IDMessage, "Message"),
		Entry("IDMessageType", websocket.IDMessageType, "MessageType"),
		Entry("IDOrigin", websocket.IDOrigin, "Origin"),
		Entry("IDReadBufferSize", websocket.IDReadBufferSize, "ReadBufferSize"),
		Entry("IDReadLimit", websocket.IDReadLimit, "ReadLimit"),
		Entry("IDReadTimeout", websocket.IDReadTimeout, "ReadTimeout"),
		Entry("IDSubprotocol", websocket.IDSubprotocol, "Subprotocol"),
		Entry("IDURLValue", websocket.IDURLValue, "URLValue"),
		Entry("IDVerbose", websocket.IDVerbose, "Verbose"),
		Entry("IDWriteBufferSize", websocket.IDWriteBufferSize, "WriteBufferSize"),
		Entry("IDWriteTimeout", websocket.IDWriteTimeout, "WriteTimeout"),
	)

})
