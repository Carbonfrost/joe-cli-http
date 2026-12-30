// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package dialer_test

import (
	"github.com/Carbonfrost/joe-cli-http/net/dialer"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id dialer.ID, text string) {
		var actual dialer.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDDialTimeout", dialer.IDDialTimeout, "DialTimeout"),
		Entry("IDDialKeepAlive", dialer.IDDialKeepAlive, "DialKeepAlive"),
		Entry("IDDisableDialKeepAlive", dialer.IDDisableDialKeepAlive, "DisableDialKeepAlive"),
		Entry("IDBindAddres", dialer.IDBindAddress, "BindAddress"),
		Entry("IDInterface", dialer.IDInterface, "Interface"),
		Entry("IDListInterface", dialer.IDListInterfaces, "ListInterfaces"),
		Entry("IDDialFallbackDelay", dialer.IDDialFallbackDelay, "DialFallbackDelay"),
		Entry("IDDisableDialFallback", dialer.IDDisableDialFallback, "DisableDialFallback"),
	)

})
