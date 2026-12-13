// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package consent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	inboundmodel "github.com/thunder-id/thunderid/internal/inboundclient/model"
	"github.com/thunder-id/thunderid/internal/system/log"
	"github.com/thunder-id/thunderid/internal/system/transaction"
	tidconsent "github.com/thunder-id/thunderid/pkg/thunderid/services/consent"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
)

type ConsentServiceTestSuite struct {
	suite.Suite
	mockStore          *consentStoreInterfaceMock
	mockInboundClients *InboundClientProviderMock
	service            *consentService
}

func TestConsentServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ConsentServiceTestSuite))
}

func (s *ConsentServiceTestSuite) SetupTest() {
	s.mockStore = newConsentStoreInterfaceMock(s.T())
	s.mockInboundClients = NewInboundClientProviderMock(s.T())
	s.service = &consentService{
		consentStore:          s.mockStore,
		transactioner:         transaction.NewNoOpTransactioner(),
		inboundClientProvider: s.mockInboundClients,
		bus:                   newDiscardingBus(s.T()),
		logger:                log.GetLogger().With(log.String(log.LoggerKeyComponentName, "ConsentService")),
	}
}

// ListPurposes tests

func (s *ConsentServiceTestSuite) TestListPurposes_GroupScoped() {
	s.mockInboundClients.On("GetInboundClientAttributes", mock.Anything, "app1").
		Return(&inboundmodel.InboundClientAttributes{
			InboundClientID: "app1", Attributes: []string{"phone", "email"},
		}, nil)

	purposes, svcErr := s.service.ListPurposes(context.Background(), tidconsent.PurposeFilter{GroupID: "app1"})

	s.Nil(svcErr)
	s.Len(purposes, 1)
	s.Equal(AttributePurposeName("app1"), purposes[0].Name)
	s.Equal("app1", purposes[0].GroupID)
	// Elements are sorted by name.
	s.Len(purposes[0].Elements, 2)
	s.Equal("email", purposes[0].Elements[0].Name)
	s.Equal("phone", purposes[0].Elements[1].Name)
	s.Equal(tidconsent.NamespaceAttribute, purposes[0].Elements[0].Namespace)
}

func (s *ConsentServiceTestSuite) TestListPurposes_GroupScoped_NoAttributes() {
	s.mockInboundClients.On("GetInboundClientAttributes", mock.Anything, "app1").
		Return(&inboundmodel.InboundClientAttributes{InboundClientID: "app1", Attributes: nil}, nil)

	purposes, svcErr := s.service.ListPurposes(context.Background(), tidconsent.PurposeFilter{GroupID: "app1"})

	s.Nil(svcErr)
	s.Empty(purposes)
}

func (s *ConsentServiceTestSuite) TestListPurposes_GroupScoped_ProviderError() {
	s.mockInboundClients.On("GetInboundClientAttributes", mock.Anything, "app1").
		Return(nil, errors.New("boom"))

	purposes, svcErr := s.service.ListPurposes(context.Background(), tidconsent.PurposeFilter{GroupID: "app1"})

	s.Nil(purposes)
	s.NotNil(svcErr)
	s.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestListPurposes_ListAll() {
	s.mockInboundClients.On("ListInboundClientAttributes", mock.Anything).Return([]inboundmodel.InboundClientAttributes{
		{InboundClientID: "app1", Attributes: []string{"email"}},
		{InboundClientID: "app2", Attributes: nil}, // no attributes -> no purpose
		{InboundClientID: "app3", Attributes: []string{"name"}},
	}, nil)

	purposes, svcErr := s.service.ListPurposes(context.Background(), tidconsent.PurposeFilter{})

	s.Nil(svcErr)
	s.Len(purposes, 2)
	names := []string{purposes[0].Name, purposes[1].Name}
	s.Contains(names, AttributePurposeName("app1"))
	s.Contains(names, AttributePurposeName("app3"))
}

func (s *ConsentServiceTestSuite) TestPurposeNames() {
	s.Equal("attributes:app1", AttributePurposeName("app1"))
	s.Equal("attributes:", AttributePurposeName(""))
	s.Equal("permissions:app1", PermissionPurposeName("app1"))
	s.Equal("permissions:", PermissionPurposeName(""))
}

func (s *ConsentServiceTestSuite) TestListPurposes_ListAll_ProviderError() {
	s.mockInboundClients.On("ListInboundClientAttributes", mock.Anything).Return(nil, errors.New("boom"))

	purposes, svcErr := s.service.ListPurposes(context.Background(), tidconsent.PurposeFilter{})

	s.Nil(purposes)
	s.NotNil(svcErr)
	s.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

// CreateConsent tests

func (s *ConsentServiceTestSuite) validCreateRequest() *tidconsent.ConsentRequest {
	return &tidconsent.ConsentRequest{
		GroupID:      "app1",
		ValidityTime: 0,
		Purposes: []tidconsent.ConsentPurposeItem{
			{Name: "attributes:app1", Elements: []tidconsent.ConsentElementApproval{
				{Name: "email", Namespace: tidconsent.NamespaceAttribute, IsUserApproved: true},
			}},
		},
		Authorizations: []tidconsent.ConsentAuthorizationRequest{
			{
				UserID: "user1",
				Type:   tidconsent.AuthorizationTypeAuthorization,
				Status: tidconsent.AuthorizationStatusApproved,
			},
		},
	}
}

func (s *ConsentServiceTestSuite) TestCreateConsent_Success() {
	s.mockStore.On("CreateConsent", mock.Anything, mock.AnythingOfType("*consent.Consent")).Return(nil)

	created, svcErr := s.service.CreateConsent(context.Background(), s.validCreateRequest())

	s.Nil(svcErr)
	s.NotNil(created)
	s.NotEmpty(created.ID)
	s.Equal("app1", created.GroupID)
	s.Equal(tidconsent.ConsentStatusActive, created.Status)
	s.Len(created.Authorizations, 1)
	s.NotEmpty(created.Authorizations[0].ID)
	s.Equal("user1", created.Authorizations[0].UserID)
	s.NotZero(created.Authorizations[0].UpdatedTime)
}

func (s *ConsentServiceTestSuite) TestCreateConsent_KeepsProperties() {
	s.mockStore.On("CreateConsent", mock.Anything, mock.MatchedBy(func(c *tidconsent.Consent) bool {
		return c.Properties.OneTime
	})).Return(nil)

	req := s.validCreateRequest()
	req.Properties = tidconsent.ConsentProperties{OneTime: true}

	created, svcErr := s.service.CreateConsent(context.Background(), req)

	s.Nil(svcErr)
	s.True(created.Properties.OneTime)
}

func (s *ConsentServiceTestSuite) TestCreateConsent_StoreError() {
	s.mockStore.On("CreateConsent", mock.Anything, mock.AnythingOfType("*consent.Consent")).
		Return(errors.New("db down"))

	created, svcErr := s.service.CreateConsent(context.Background(), s.validCreateRequest())

	s.Nil(created)
	s.NotNil(svcErr)
	s.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestCreateConsent_ValidationErrors() {
	cases := []struct {
		name    string
		request *tidconsent.ConsentRequest
		code    string
	}{
		{"nil request", nil, ErrorInvalidRequestFormat.Code},
		{"empty group", &tidconsent.ConsentRequest{GroupID: ""}, ErrorInvalidRequestFormat.Code},
		{
			"empty purpose name",
			&tidconsent.ConsentRequest{GroupID: "app1", Purposes: []tidconsent.ConsentPurposeItem{{Name: ""}}},
			ErrorInvalidRequestFormat.Code,
		},
		{
			"invalid element namespace",
			&tidconsent.ConsentRequest{GroupID: "app1", Purposes: []tidconsent.ConsentPurposeItem{
				{Name: "p", Elements: []tidconsent.ConsentElementApproval{{Name: "email", Namespace: "bogus"}}},
			}},
			ErrorInvalidNamespace.Code,
		},
		{
			"empty authorization user",
			&tidconsent.ConsentRequest{GroupID: "app1", Authorizations: []tidconsent.ConsentAuthorizationRequest{
				{
					UserID: "",
					Type:   tidconsent.AuthorizationTypeAuthorization,
					Status: tidconsent.AuthorizationStatusApproved,
				},
			}},
			ErrorInvalidRequestFormat.Code,
		},
		{
			"invalid authorization type",
			&tidconsent.ConsentRequest{GroupID: "app1", Authorizations: []tidconsent.ConsentAuthorizationRequest{
				{UserID: "user1", Type: "bogus", Status: tidconsent.AuthorizationStatusApproved},
			}},
			ErrorInvalidAuthorizationType.Code,
		},
		{
			"invalid authorization status",
			&tidconsent.ConsentRequest{GroupID: "app1", Authorizations: []tidconsent.ConsentAuthorizationRequest{
				{UserID: "user1", Type: tidconsent.AuthorizationTypeAuthorization, Status: "bogus"},
			}},
			ErrorInvalidAuthorizationStatus.Code,
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			created, svcErr := s.service.CreateConsent(context.Background(), tc.request)
			s.Nil(created)
			s.NotNil(svcErr)
			s.Equal(tc.code, svcErr.Code)
		})
	}
	// No store call should have happened for validation failures.
	s.mockStore.AssertNotCalled(s.T(), "CreateConsent", mock.Anything, mock.Anything)
}

// UpdateConsent tests

func (s *ConsentServiceTestSuite) TestUpdateConsent_MissingID() {
	created, svcErr := s.service.UpdateConsent(context.Background(), "", s.validCreateRequest())

	s.Nil(created)
	s.NotNil(svcErr)
	s.Equal(ErrorMissingConsentID.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestUpdateConsent_NotFound() {
	s.mockStore.On("GetConsent", mock.Anything, "c1").Return(nil, errConsentNotFound)

	created, svcErr := s.service.UpdateConsent(context.Background(), "c1", s.validCreateRequest())

	s.Nil(created)
	s.NotNil(svcErr)
	s.Equal(ErrorConsentNotFound.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestUpdateConsent_Success() {
	existing := &tidconsent.Consent{
		ID:      "c1",
		GroupID: "app1",
		Status:  tidconsent.ConsentStatusActive,
	}
	s.mockStore.On("GetConsent", mock.Anything, "c1").Return(existing, nil)
	s.mockStore.On("UpdateConsent", mock.Anything, mock.AnythingOfType("*consent.Consent")).Return(nil)

	req := s.validCreateRequest()
	req.ValidityTime = 999

	updated, svcErr := s.service.UpdateConsent(context.Background(), "c1", req)

	s.Nil(svcErr)
	s.NotNil(updated)
	s.Equal("c1", updated.ID)
	// GroupID and Status are preserved from the existing record.
	s.Equal("app1", updated.GroupID)
	s.Equal(tidconsent.ConsentStatusActive, updated.Status)
	s.Equal(int64(999), updated.ValidityTime)
	s.Len(updated.Authorizations, 1)
	s.NotEmpty(updated.Authorizations[0].ID)
}

func (s *ConsentServiceTestSuite) TestUpdateConsent_ReplacesProperties() {
	existing := &tidconsent.Consent{
		ID:         "c1",
		GroupID:    "app1",
		Status:     tidconsent.ConsentStatusActive,
		Properties: tidconsent.ConsentProperties{OneTime: true},
	}
	s.mockStore.On("GetConsent", mock.Anything, "c1").Return(existing, nil)
	s.mockStore.On("UpdateConsent", mock.Anything, mock.MatchedBy(func(c *tidconsent.Consent) bool {
		return c.Properties == (tidconsent.ConsentProperties{})
	})).Return(nil)

	updated, svcErr := s.service.UpdateConsent(context.Background(), "c1", s.validCreateRequest())

	s.Nil(svcErr)
	// A decision that is remembered must not keep the flag of an earlier one time decision.
	s.Equal(tidconsent.ConsentProperties{}, updated.Properties)
}

func (s *ConsentServiceTestSuite) TestUpdateConsent_StoreError() {
	existing := &tidconsent.Consent{ID: "c1", GroupID: "app1", Status: tidconsent.ConsentStatusActive}
	s.mockStore.On("GetConsent", mock.Anything, "c1").Return(existing, nil)
	s.mockStore.On("UpdateConsent", mock.Anything, mock.AnythingOfType("*consent.Consent")).
		Return(errors.New("db down"))

	updated, svcErr := s.service.UpdateConsent(context.Background(), "c1", s.validCreateRequest())

	s.Nil(updated)
	s.NotNil(svcErr)
	s.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestUpdateConsent_ValidationError() {
	updated, svcErr := s.service.UpdateConsent(context.Background(), "c1", &tidconsent.ConsentRequest{GroupID: ""})

	s.Nil(updated)
	s.NotNil(svcErr)
	s.Equal(ErrorInvalidRequestFormat.Code, svcErr.Code)
	s.mockStore.AssertNotCalled(s.T(), "GetConsent", mock.Anything, mock.Anything)
}

// SearchConsents tests

func (s *ConsentServiceTestSuite) TestSearchConsents_InvalidStatusFilter() {
	consents, svcErr := s.service.SearchConsents(context.Background(),
		tidconsent.ConsentFilter{ConsentStatus: "BOGUS"})

	s.Nil(consents)
	s.NotNil(svcErr)
	s.Equal(ErrorInvalidConsentStatus.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestSearchConsents_StoreError() {
	s.mockStore.On("SearchConsents", mock.Anything, mock.Anything).Return(nil, errors.New("db down"))

	consents, svcErr := s.service.SearchConsents(context.Background(), tidconsent.ConsentFilter{GroupID: "app1"})

	s.Nil(consents)
	s.NotNil(svcErr)
	s.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (s *ConsentServiceTestSuite) TestSearchConsents_ExpiredStatusDerived() {
	// A consent whose validity time has elapsed is reported as EXPIRED even though it is stored
	// as ACTIVE; a consent with no validity time stays ACTIVE.
	stored := []*tidconsent.Consent{
		{ID: "expired", Status: tidconsent.ConsentStatusActive, ValidityTime: 1},
		{ID: "active", Status: tidconsent.ConsentStatusActive, ValidityTime: 0},
	}
	s.mockStore.On("SearchConsents", mock.Anything, mock.Anything).Return(stored, nil)

	consents, svcErr := s.service.SearchConsents(context.Background(), tidconsent.ConsentFilter{GroupID: "app1"})

	s.Nil(svcErr)
	s.Len(consents, 2)
	byID := map[string]tidconsent.ConsentStatus{}
	for _, c := range consents {
		byID[c.ID] = c.Status
	}
	s.Equal(tidconsent.ConsentStatusExpired, byID["expired"])
	s.Equal(tidconsent.ConsentStatusActive, byID["active"])
}

func (s *ConsentServiceTestSuite) TestSearchConsents_StatusFilterAppliesToEffectiveStatus() {
	stored := []*tidconsent.Consent{
		{ID: "expired", Status: tidconsent.ConsentStatusActive, ValidityTime: 1},
		{ID: "active", Status: tidconsent.ConsentStatusActive, ValidityTime: 0},
	}
	s.mockStore.On("SearchConsents", mock.Anything, mock.Anything).Return(stored, nil)

	// Filtering for ACTIVE must exclude the record that is effectively expired.
	consents, svcErr := s.service.SearchConsents(context.Background(),
		tidconsent.ConsentFilter{GroupID: "app1", ConsentStatus: tidconsent.ConsentStatusActive})

	s.Nil(svcErr)
	s.Len(consents, 1)
	s.Equal("active", consents[0].ID)
}

// effectiveStatus tests

func (s *ConsentServiceTestSuite) TestEffectiveStatus() {
	const now = int64(1000)
	cases := []struct {
		name         string
		status       tidconsent.ConsentStatus
		validityTime int64
		expected     tidconsent.ConsentStatus
	}{
		{"never expires", tidconsent.ConsentStatusActive, 0, tidconsent.ConsentStatusActive},
		{"negative validity never expires", tidconsent.ConsentStatusActive, -5, tidconsent.ConsentStatusActive},
		{"not yet expired", tidconsent.ConsentStatusActive, now + 1, tidconsent.ConsentStatusActive},
		{"boundary equal is expired", tidconsent.ConsentStatusActive, now, tidconsent.ConsentStatusExpired},
		{"past validity is expired", tidconsent.ConsentStatusActive, now - 1, tidconsent.ConsentStatusExpired},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			s.Equal(tc.expected, effectiveStatus(tc.status, tc.validityTime, now))
		})
	}
}

func (s *ConsentServiceTestSuite) TestBuildAuthorizations_StampsIDAndTime() {
	before := time.Now().Unix()
	auths, err := buildAuthorizations([]tidconsent.ConsentAuthorizationRequest{
		{
			UserID: "user1",
			Type:   tidconsent.AuthorizationTypeAuthorization,
			Status: tidconsent.AuthorizationStatusApproved,
		},
	})

	s.NoError(err)
	s.Len(auths, 1)
	s.NotEmpty(auths[0].ID)
	s.Equal("user1", auths[0].UserID)
	s.GreaterOrEqual(auths[0].UpdatedTime, before)
}
