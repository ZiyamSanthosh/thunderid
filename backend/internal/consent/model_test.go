// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package consent

import (
	"testing"

	"github.com/stretchr/testify/suite"

	tidconsent "github.com/thunder-id/thunderid/pkg/thunderid/services/consent"
)

type ConsentModelTestSuite struct {
	suite.Suite
}

func TestConsentModelTestSuite(t *testing.T) {
	suite.Run(t, new(ConsentModelTestSuite))
}

func (s *ConsentModelTestSuite) TestConsentStatus_IsValid() {
	cases := []struct {
		status tidconsent.ConsentStatus
		valid  bool
	}{
		{tidconsent.ConsentStatusActive, true},
		{tidconsent.ConsentStatusExpired, true},
		{"UNKNOWN", false},
		{"", false},
	}
	for _, tc := range cases {
		s.Equal(tc.valid, tc.status.IsValid())
	}
}

func (s *ConsentModelTestSuite) TestNamespace_IsValid() {
	cases := []struct {
		namespace tidconsent.Namespace
		valid     bool
	}{
		{tidconsent.NamespaceAttribute, true},
		{tidconsent.NamespacePermission, true},
		{"other", false},
		{"", false},
	}
	for _, tc := range cases {
		s.Equal(tc.valid, tc.namespace.IsValid())
	}
}

func (s *ConsentModelTestSuite) TestConsentAuthorizationType_IsValid() {
	cases := []struct {
		authType tidconsent.ConsentAuthorizationType
		valid    bool
	}{
		{tidconsent.AuthorizationTypeAuthorization, true},
		{tidconsent.AuthorizationTypeReAuthorization, true},
		{"OTHER", false},
		{"", false},
	}
	for _, tc := range cases {
		s.Equal(tc.valid, tc.authType.IsValid())
	}
}

func (s *ConsentModelTestSuite) TestConsentAuthorizationStatus_IsValid() {
	cases := []struct {
		status tidconsent.ConsentAuthorizationStatus
		valid  bool
	}{
		{tidconsent.AuthorizationStatusCreated, true},
		{tidconsent.AuthorizationStatusApproved, true},
		{tidconsent.AuthorizationStatusRejected, true},
		{"OTHER", false},
		{"", false},
	}
	for _, tc := range cases {
		s.Equal(tc.valid, tc.status.IsValid())
	}
}
