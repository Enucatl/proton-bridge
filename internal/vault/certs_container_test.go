//go:build container

// Copyright (c) 2026 Proton AG
//
// This file is part of Proton Mail Bridge.
//
// Proton Mail Bridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Proton Mail Bridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with Proton Mail Bridge.  If not, see <https://www.gnu.org/licenses/>.

package vault

import (
	"crypto/tls"
	"os"
	"path/filepath"
	"testing"

	"github.com/ProtonMail/gluon/async"
	"github.com/stretchr/testify/require"
)

func TestContainerStoredCertPersists(t *testing.T) {
	dir, cache, vaultKey := t.TempDir(), t.TempDir(), []byte("test key")
	v, corrupt, err := New(dir, cache, vaultKey, async.NoopPanicHandler{})
	require.NoError(t, err)
	require.NoError(t, corrupt)
	pair := v.GetCerts().Bridge
	require.NotEmpty(t, pair.Cert)
	require.NotEmpty(t, pair.Key)
	_, err = tls.X509KeyPair(pair.Cert, pair.Key)
	require.NoError(t, err)
	require.NoError(t, v.Close())

	v, corrupt, err = New(dir, cache, vaultKey, async.NoopPanicHandler{})
	require.NoError(t, err)
	require.NoError(t, corrupt)
	require.Equal(t, pair, v.GetCerts().Bridge)
	require.NoError(t, v.Close())
}

func TestContainerPolicyPersistsAndSkipsIdenticalWrites(t *testing.T) {
	dir, cache, vaultKey := t.TempDir(), t.TempDir(), []byte("test key")
	v, corrupt, err := New(dir, cache, vaultKey, async.NoopPanicHandler{})
	require.NoError(t, err)
	require.NoError(t, corrupt)
	require.NoError(t, v.SetIMAPPort(2143))
	require.NoError(t, v.SetSMTPPort(2025))

	pemDir := t.TempDir()
	certPath, keyPath := filepath.Join(pemDir, "cert.pem"), filepath.Join(pemDir, "key.pem")
	require.NoError(t, v.ApplyContainerPolicy(certPath, keyPath))
	require.NoError(t, v.Close())

	v, corrupt, err = New(dir, cache, vaultKey, async.NoopPanicHandler{})
	require.NoError(t, err)
	require.NoError(t, corrupt)
	data := v.getSafe()
	require.Equal(t, 1143, data.Settings.IMAPPort)
	require.Equal(t, 1025, data.Settings.SMTPPort)
	require.True(t, data.Settings.IMAPSSL)
	require.True(t, data.Settings.SMTPSSL)
	require.False(t, data.Settings.AutoUpdate)
	require.Equal(t, certPath, data.Certs.CustomCertPath)
	require.Equal(t, keyPath, data.Certs.CustomKeyPath)

	original, err := os.ReadFile(v.Path())
	require.NoError(t, err)
	require.NoError(t, v.ApplyContainerPolicy(certPath, keyPath))
	current, err := os.ReadFile(v.Path())
	require.NoError(t, err)
	require.Equal(t, original, current)
	require.NoError(t, v.Close())
}
