// Copyright 2026 The ThunderID Authors
// SPDX-License-Identifier: Apache-2.0

package thunderid

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/thunder-id/thunderid/internal/system/security"
	"github.com/thunder-id/thunderid/internal/system/transaction"
)

type ContextTestSuite struct {
	suite.Suite
}

func TestContextTestSuite(t *testing.T) {
	suite.Run(t, new(ContextTestSuite))
}

func (s *ContextTestSuite) TestAsSystem() {
	s.True(security.IsRuntimeContext(AsSystem(context.Background())))
}

func (s *ContextTestSuite) TestContextWithTx_CoversOnlyTheDatasourcesOfThePool() {
	shared, other := &sql.DB{}, &sql.DB{}
	tx := &sql.Tx{}
	inst := &Instance{base: &base{pools: map[*sql.DB][]Datasource{
		shared: {DatasourceConfig, DatasourceEntity},
		other:  {DatasourceRuntimeTransient},
	}}}

	ctx := inst.ContextWithTx(context.Background(), shared, tx)

	s.Same(tx, transaction.KeyedTxFromContext(ctx, string(DatasourceConfig)))
	s.Same(tx, transaction.KeyedTxFromContext(ctx, string(DatasourceEntity)))
	s.Nil(transaction.KeyedTxFromContext(ctx, string(DatasourceRuntimeTransient)))
	s.Nil(transaction.KeyedTxFromContext(ctx, string(DatasourceRuntimePersistent)))
}

func (s *ContextTestSuite) TestContextWithTx_UnknownPool() {
	inst := &Instance{base: &base{pools: map[*sql.DB][]Datasource{}}}

	ctx := inst.ContextWithTx(context.Background(), &sql.DB{}, &sql.Tx{})

	s.Nil(transaction.KeyedTxFromContext(ctx, string(DatasourceConfig)))
}
