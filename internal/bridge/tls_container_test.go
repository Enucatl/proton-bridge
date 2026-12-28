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

//go:build container

package bridge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ProtonMail/gluon/async"
	"github.com/ProtonMail/proton-bridge/v3/internal/certs"
	"github.com/ProtonMail/proton-bridge/v3/internal/vault"
	"github.com/stretchr/testify/require"
)

func TestContainerRequiresConfiguredCertificate(t *testing.T) {
	dir := t.TempDir()
	v, corrupt, err := vault.New(dir, t.TempDir(), []byte("key"), async.NoopPanicHandler{})
	require.NoError(t, err)
	require.NoError(t, corrupt)
	defer v.Close()

	b := &Bridge{vault: v}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	cert, key, err := certs.GenerateWindowsTLSCertificate()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(certPath, cert, 0o600))
	require.NoError(t, os.WriteFile(keyPath, key, 0o600))
	require.NoError(t, v.ApplyContainerPolicy(certPath, keyPath))
	require.NoError(t, b.initTLS())
	chain := b.ActiveCertificateChain()
	require.True(t, b.usesCustomTLSCert)

	require.NoError(t, os.Remove(keyPath))
	require.Equal(t, chain, b.ActiveCertificateChain())
	require.Error(t, b.initTLS())
	require.NoError(t, v.ApplyContainerPolicy(certPath, ""))
	require.Error(t, b.initTLS())
	require.NoError(t, v.ApplyContainerPolicy("", ""))
	require.NoError(t, b.initTLS())
	require.NotEqual(t, chain, b.ActiveCertificateChain())
}
