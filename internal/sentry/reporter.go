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
	"fmt"
	"os"
	"time"

	"github.com/ProtonMail/gluon/reporter"
	"github.com/ProtonMail/proton-bridge/v3/pkg/algo"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

type Reporter struct {
	NullSentryReporter
}

type Identifier interface {
	GetUserAgent() string
}

func GetProtectedHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "Unknown"
	}
	return algo.HashBase64SHA256(hostname)
}

func GetTimeZone() string {
	zone, offset := time.Now().Zone()
	return fmt.Sprintf("%s%+d", zone, offset/3600)
}

// NewReporter creates a reporter with crash reporting disabled.
func NewReporter(string, Identifier) *Reporter {
	return &Reporter{}
}

func ReportError(r reporter.Reporter, msg string, err error) {
	if rerr := r.ReportMessageWithContext(msg, reporter.Context{
		"error": err.Error(),
	}); rerr != nil {
		logrus.WithError(rerr).WithField("msg", msg).Error("Failed to send report")
	}
}

// SkipDuringUnwind is a no-op while crash reporting is disabled.
func SkipDuringUnwind() {}

// EnhanceSentryEvent swaps type with value on exceptions.
func EnhanceSentryEvent(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	for idx, exception := range event.Exception {
		exception.Type, exception.Value = exception.Value, exception.Type
		event.Exception[idx] = exception
	}
	return event
}

// Flush is a no-op while crash reporting is disabled.
func Flush(time.Duration) {}

type NullSentryReporter struct{}

func (n NullSentryReporter) ReportException(any) error {
	return nil
}

func (n NullSentryReporter) ReportMessage(string) error {
	return nil
}

func (n NullSentryReporter) ReportMessageWithContext(string, reporter.Context) error {
	return nil
}

func (n NullSentryReporter) ReportWarningWithContext(string, reporter.Context) error {
	return nil
}

func (n NullSentryReporter) ReportMessageWithContextAndTags(string, reporter.Context, reporter.Tags) error {
	return nil
}

func (n NullSentryReporter) ReportExceptionWithContext(any, reporter.Context) error {
	return nil
}
