// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package tokenmgt

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/thunder-id/thunderid/internal/oauth/oauth2/revocation"
	"github.com/thunder-id/thunderid/internal/system/security"
	tidtoken "github.com/thunder-id/thunderid/pkg/thunderid/services/token"
	tidcommon "github.com/thunder-id/thunderid/pkg/thunderidengine/common"
	"github.com/thunder-id/thunderid/tests/mocks/oauth/oauth2/introspectmock"
	"github.com/thunder-id/thunderid/tests/mocks/oauth/oauth2/revocationmock"
	"github.com/thunder-id/thunderid/tests/mocks/oauth/oauth2/tokenservicemock"
)

type TokenMgtServiceTestSuite struct {
	suite.Suite
	validator     *tokenservicemock.TokenValidatorInterfaceMock
	introspection *introspectmock.TokenIntrospectionServiceInterfaceMock
	revocationSvc *revocationmock.RevocationServiceInterfaceMock
	service       TokenMgtServiceInterface
	systemCtx     context.Context
}

func TestTokenMgtServiceTestSuite(t *testing.T) {
	suite.Run(t, new(TokenMgtServiceTestSuite))
}

func (suite *TokenMgtServiceTestSuite) SetupTest() {
	suite.validator = tokenservicemock.NewTokenValidatorInterfaceMock(suite.T())
	suite.introspection = introspectmock.NewTokenIntrospectionServiceInterfaceMock(suite.T())
	suite.revocationSvc = revocationmock.NewRevocationServiceInterfaceMock(suite.T())
	suite.service = newTokenMgtService(suite.validator, suite.introspection, suite.revocationSvc)
	suite.systemCtx = security.WithRuntimeContext(context.Background())
}

func (suite *TokenMgtServiceTestSuite) TestInitializeReturnsAService() {
	suite.NotNil(Initialize(suite.validator, suite.revocationSvc))
}

func (suite *TokenMgtServiceTestSuite) TestEveryMethodRefusesANonSystemCaller() {
	ctx := context.Background()
	calls := map[string]func() *tidcommon.ServiceError{
		"ValidateAccessToken": func() *tidcommon.ServiceError {
			_, svcErr := suite.service.ValidateAccessToken(ctx, "token")
			return svcErr
		},
		"IntrospectToken": func() *tidcommon.ServiceError {
			_, svcErr := suite.service.IntrospectToken(ctx, "token", "")
			return svcErr
		},
		"RevokeToken":       func() *tidcommon.ServiceError { return suite.service.RevokeToken(ctx, "token") },
		"RevokeTokenFamily": func() *tidcommon.ServiceError { return suite.service.RevokeTokenFamily(ctx, "tfid") },
		"RevokeUserTokens":  func() *tidcommon.ServiceError { return suite.service.RevokeUserTokens(ctx, "user-1") },
	}
	for name, call := range calls {
		suite.Run(name, func() {
			svcErr := call()
			suite.Require().NotNil(svcErr)
			suite.Equal(tidcommon.ErrorUnauthorized.Code, svcErr.Code)
		})
	}
}

func (suite *TokenMgtServiceTestSuite) TestAnEmptyValueIsRefusedBeforeAnyServiceIsCalled() {
	ctx := suite.systemCtx
	calls := map[string]func() *tidcommon.ServiceError{
		"ValidateAccessToken": func() *tidcommon.ServiceError {
			_, svcErr := suite.service.ValidateAccessToken(ctx, "")
			return svcErr
		},
		"IntrospectToken": func() *tidcommon.ServiceError {
			_, svcErr := suite.service.IntrospectToken(ctx, "", "")
			return svcErr
		},
		"RevokeToken":       func() *tidcommon.ServiceError { return suite.service.RevokeToken(ctx, "") },
		"RevokeTokenFamily": func() *tidcommon.ServiceError { return suite.service.RevokeTokenFamily(ctx, "") },
		"RevokeUserTokens":  func() *tidcommon.ServiceError { return suite.service.RevokeUserTokens(ctx, "") },
	}
	for name, call := range calls {
		suite.Run(name, func() {
			svcErr := call()
			suite.Require().NotNil(svcErr)
			suite.Equal(ErrorInvalidRequest.Code, svcErr.Code)
		})
	}
}

func (suite *TokenMgtServiceTestSuite) TestValidateAccessTokenReturnsTheValidatorClaims() {
	claims := &tidtoken.AccessTokenClaims{Sub: "user-1", ClientID: "client-1"}
	suite.validator.EXPECT().ValidateAccessToken(suite.systemCtx, "token").Return(claims, nil)

	result, svcErr := suite.service.ValidateAccessToken(suite.systemCtx, "token")

	suite.Nil(svcErr)
	suite.Same(claims, result)
}

func (suite *TokenMgtServiceTestSuite) TestValidateAccessTokenRefusesATokenTheValidatorRejects() {
	suite.validator.EXPECT().ValidateAccessToken(suite.systemCtx, "token").Return(nil, errors.New("expired"))

	result, svcErr := suite.service.ValidateAccessToken(suite.systemCtx, "token")

	suite.Nil(result)
	suite.Require().NotNil(svcErr)
	suite.Equal(ErrorInvalidToken.Code, svcErr.Code)
}

func (suite *TokenMgtServiceTestSuite) TestIntrospectTokenReturnsTheIntrospectionResponse() {
	response := &tidtoken.IntrospectResponse{Active: true, Sub: "user-1"}
	suite.introspection.EXPECT().IntrospectToken(suite.systemCtx, "token", "access_token").Return(response, nil)

	result, svcErr := suite.service.IntrospectToken(suite.systemCtx, "token", "access_token")

	suite.Nil(svcErr)
	suite.Same(response, result)
}

func (suite *TokenMgtServiceTestSuite) TestIntrospectTokenFailureIsAServerError() {
	suite.introspection.EXPECT().IntrospectToken(suite.systemCtx, "token", "").Return(nil, errors.New("boom"))

	result, svcErr := suite.service.IntrospectToken(suite.systemCtx, "token", "")

	suite.Nil(result)
	suite.Require().NotNil(svcErr)
	suite.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (suite *TokenMgtServiceTestSuite) TestRevokeTokenSkipsTheClientOwnershipCheck() {
	suite.revocationSvc.EXPECT().RevokeToken(suite.systemCtx, "token", "", "").
		Return(revocation.RevokeOutcomeRevoked, nil)

	suite.Nil(suite.service.RevokeToken(suite.systemCtx, "token"))
}

func (suite *TokenMgtServiceTestSuite) TestRevokeTokenFailureIsAServerError() {
	suite.revocationSvc.EXPECT().RevokeToken(suite.systemCtx, "token", "", "").
		Return(revocation.RevokeOutcomeRevoked, errors.New("store down"))

	svcErr := suite.service.RevokeToken(suite.systemCtx, "token")

	suite.Require().NotNil(svcErr)
	suite.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (suite *TokenMgtServiceTestSuite) TestRevokeTokenFamilyRecordsAnExplicitFamilyRevocation() {
	suite.revocationSvc.EXPECT().
		RevokeTokenFamily(suite.systemCtx, "tfid", revocation.RevocationReasonExplicitTokenFamily).Return(nil)

	suite.Nil(suite.service.RevokeTokenFamily(suite.systemCtx, "tfid"))
}

func (suite *TokenMgtServiceTestSuite) TestRevokeTokenFamilyFailureIsAServerError() {
	suite.revocationSvc.EXPECT().
		RevokeTokenFamily(suite.systemCtx, "tfid", revocation.RevocationReasonExplicitTokenFamily).
		Return(errors.New("store down"))

	svcErr := suite.service.RevokeTokenFamily(suite.systemCtx, "tfid")

	suite.Require().NotNil(svcErr)
	suite.Equal(tidcommon.InternalServerError.Code, svcErr.Code)
}

func (suite *TokenMgtServiceTestSuite) TestRevokeUserTokensRevokesTheSubjectsEarlierTokens() {
	before := time.Now().UTC()
	suite.revocationSvc.EXPECT().RevokeCriteriaBatch(suite.systemCtx,
		mock.MatchedBy(func(revocations []revocation.CriteriaRevocation) bool {
			if len(revocations) != 1 {
				return false
			}
			r := revocations[0]
			return r.Criterion == revocation.Criterion{Type: revocation.CriterionTypeSubject, Value: "user-1"} &&
				r.Mode == revocation.RevocationModeBeforeAction &&
				r.Reason == revocation.RevocationReasonExplicitSubject &&
				!r.Cutoff.Before(before)
		})).Return(nil)

	suite.Nil(suite.service.RevokeUserTokens(suite.systemCtx, "user-1"))
}

func (suite *TokenMgtServiceTestSuite) TestRevokeUserTokensReturnsTheRevocationError() {
	refusal := &tidcommon.ServiceError{Type: tidcommon.ClientErrorType, Code: "RVS-1001"}
	suite.revocationSvc.EXPECT().RevokeCriteriaBatch(suite.systemCtx, mock.Anything).Return(refusal)

	suite.Same(refusal, suite.service.RevokeUserTokens(suite.systemCtx, "user-1"))
}
