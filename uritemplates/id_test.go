// Copyright 2026 The Joe-cli Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uritemplates_test

import (
	"github.com/Carbonfrost/joe-cli-http/uritemplates"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ID", func() {

	DescribeTable("marshaling", func(id uritemplates.ID, text string) {
		var actual uritemplates.ID
		Expect(actual.UnmarshalText([]byte(text))).NotTo(HaveOccurred())
		Expect(actual).To(Equal(id))

		Expect(id.MarshalText()).To(Equal([]byte(text)))
		Expect(id.String()).To(Equal(text))
	},

		Entry("IDPartialExpand", uritemplates.IDPartialExpand, "PartialExpand"),
		Entry("IDTemplate", uritemplates.IDTemplate, "Template"),
		Entry("IDURITemplateVar", uritemplates.IDURITemplateVar, "URITemplateVar"),
		Entry("IDURITemplateVars", uritemplates.IDURITemplateVars, "URITemplateVars"),
	)

})
