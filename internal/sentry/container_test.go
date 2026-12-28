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
// along with Proton Mail Bridge. If not, see <https://www.gnu.org/licenses/>.

package sentry

import (
	"context"
	"testing"
	"time"

	sentrysdk "github.com/getsentry/sentry-go"
	"github.com/stretchr/testify/require"
)

type countingTransport struct {
	events  int
	flushes int
}

func (*countingTransport) Configure(sentrysdk.ClientOptions) {}

func (*countingTransport) Close() {}

func (transport *countingTransport) FlushWithContext(context.Context) bool {
	transport.flushes++
	return true
}

func (transport *countingTransport) SendEvent(*sentrysdk.Event) {
	transport.events++
}

func (transport *countingTransport) Flush(time.Duration) bool {
	transport.flushes++
	return true
}

func TestContainerDoesNotSendCrashReports(t *testing.T) {
	t.Setenv("PROTONMAIL_ENV", "production")
	transport := &countingTransport{}
	client, err := sentrysdk.NewClient(sentrysdk.ClientOptions{
		Dsn:       "https://test@example.invalid/1",
		Transport: transport,
	})
	require.NoError(t, err)
	hub := sentrysdk.CurrentHub()
	previous := hub.Client()
	hub.BindClient(client)
	t.Cleanup(func() { hub.BindClient(previous) })

	// Verify that the configured SDK can send and flush through the test transport.
	require.NotNil(t, sentrysdk.CaptureMessage("transport check"))
	require.True(t, sentrysdk.Flush(time.Second))
	require.Equal(t, 1, transport.events)
	require.Equal(t, 1, transport.flushes)

	reporter := NewReporter("Bridge", nil)
	context := map[string]any{"context": "private"}
	tags := map[string]string{"tag": "private"}
	require.NoError(t, reporter.ReportException("private"))
	require.NoError(t, reporter.ReportExceptionWithContext("private", context))
	require.NoError(t, reporter.ReportMessage("private"))
	require.NoError(t, reporter.ReportMessageWithContext("private", context))
	require.NoError(t, reporter.ReportMessageWithContextAndTags("private", context, tags))
	require.NoError(t, reporter.ReportWarningWithContext("private", context))
	SkipDuringUnwind()
	Flush(time.Second)

	require.Equal(t, 1, transport.events)
	require.Equal(t, 1, transport.flushes)
}
