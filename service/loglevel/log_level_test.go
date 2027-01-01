//
// Copyright (c) 2024-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package loglevel_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-conf"
	"github.com/tdrn-org/go-conf/service/loglevel"
)

func TestLogLevelService(t *testing.T) {
	logLevel, ok := conf.LookupService[loglevel.LogLevelService]()
	require.True(t, ok)
	require.NotNil(t, logLevel)
	// Check default
	require.Equal(t, slog.LevelInfo, logLevel.LevelVar().Level())
	// Check set
	logLevel.LevelVar().Set(slog.LevelDebug)
	require.Equal(t, slog.LevelDebug, logLevel.LevelVar().Level())
	// Check value after re-lookup
	levelVar := loglevel.LevelVar()
	require.NotNil(t, levelVar)
	require.Equal(t, slog.LevelDebug, levelVar.Level())
}
