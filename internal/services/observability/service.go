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

package observability

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/ProtonMail/gluon/async"
	"github.com/ProtonMail/go-proton-api"
	"github.com/ProtonMail/proton-bridge/v3/internal/locations"
	"github.com/ProtonMail/proton-bridge/v3/internal/services/telemetry"
	"github.com/ProtonMail/proton-bridge/v3/pkg/utils"
	"github.com/sirupsen/logrus"
)

const maxStorageSize = 5000

// Sender - interface maps to the observability service methods,
// so we can easily pass them down to relevant components.
type Sender interface {
	AddMetrics(metrics ...proton.ObservabilityMetric)
	AddDistinctMetrics(errType DistinctionMetricTypeEnum, metrics ...proton.ObservabilityMetric)
	AddTimeLimitedMetric(metricType DistinctionMetricTypeEnum, metric proton.ObservabilityMetric)
	GetEmailClient() string
}

type BasicSender interface {
	AddMetrics(metric ...proton.ObservabilityMetric)
}

// Service implements observability hooks for headless Bridge, where metrics are disabled.
type Service struct {
	cachePath string
	log       *logrus.Entry

	metricStore     []proton.ObservabilityMetric
	metricStoreLock sync.Mutex
}

// NewTestService initializes the cache state used by the upstream cache tests.
func NewTestService() *Service {
	return &Service{
		metricStore: make([]proton.ObservabilityMetric, 0),
		log:         logrus.WithFields(logrus.Fields{"pkg": "observability"}),
	}
}

func WithObservability(_ *locations.Locations, fn func(service *Service) error) error {
	return fn(new(Service))
}

func (s *Service) Initialize(context.Context, async.PanicHandler) {}

func (s *Service) Run(settingsGetter) {}

func (s *Service) RegisterUserClient(string, *proton.Client, *telemetry.Service, string) {}

func (s *Service) DeregisterUserClient(string) {}

func (s *Service) Stop() {}

func (s *Service) AddMetrics(...proton.ObservabilityMetric) {}

func (s *Service) AddDistinctMetrics(DistinctionMetricTypeEnum, ...proton.ObservabilityMetric) {}

func (s *Service) AddTimeLimitedMetric(DistinctionMetricTypeEnum, proton.ObservabilityMetric) {}

func (s *Service) GetEmailClient() string { return "" }

func (s *Service) ModifyHeartbeatInterval(time.Duration) {}

func ModifyThrottlePeriod(time.Duration) {}

func ModifyUserMetricInterval(time.Duration) {}

func (s *Service) readCacheFile() {
	if s.cachePath == "" {
		return
	}

	file, err := os.Open(s.cachePath)
	if err != nil {
		s.log.WithError(err).Info("Unable to open cache file")
		return
	}

	defer func(file *os.File) {
		if err := file.Close(); err != nil {
			s.log.WithError(err).Error("Unable to close cache file after read")
		}
	}(file)

	s.withMetricStoreLock(func() {
		if err = json.NewDecoder(file).Decode(&s.metricStore); err != nil {
			s.log.WithError(err).Error("Unable to decode cache file")
		}

		// Since we omit marshalling the field, we need to explicitly overwrite it.
		for i := range s.metricStore {
			s.metricStore[i].ShouldCache = true
		}
	})
}

func (s *Service) writeCacheFile() {
	if s.cachePath == "" {
		return
	}

	file, err := os.Create(s.cachePath)
	if err != nil {
		s.log.WithError(err).Warn("Unable to create cache file")
		return
	}

	defer func(file *os.File) {
		if err := file.Close(); err != nil {
			s.log.WithError(err).Error("Unable to close cache file after write")
		}
	}(file)

	s.withMetricStoreLock(func() {
		metricsToCache := utils.Filter(s.metricStore, func(m proton.ObservabilityMetric) bool {
			return m.ShouldCache
		})

		if err = json.NewEncoder(file).Encode(metricsToCache); err != nil {
			s.log.WithError(err).Error("Unable to encode data to cache file")
		}
	})
}

func (s *Service) addMetrics(metric ...proton.ObservabilityMetric) {
	s.withMetricStoreLock(func() {
		metricStoreLength := len(s.metricStore)
		if metricStoreLength >= maxStorageSize {
			s.log.Info("Max metric storage size has been exceeded. Dropping oldest metrics.")

			dropCount := metricStoreLength - maxStorageSize + 1
			s.metricStore = s.metricStore[dropCount:]
		}
		s.metricStore = append(s.metricStore, metric...)
	})
}

func (s *Service) flushMetricsTest() {
	s.withMetricStoreLock(func() {
		s.metricStore = make([]proton.ObservabilityMetric, 0)
	})
}

func (s *Service) withMetricStoreLock(fn func()) {
	s.metricStoreLock.Lock()
	defer s.metricStoreLock.Unlock()
	fn()
}
