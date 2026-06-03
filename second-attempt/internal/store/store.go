package store

/*
	Package to handle data store and mutex functionality
*/

import (
	"encoding/csv"
	"log"
	"os"
	"sync"

	"device-statistics/internal/models"
)

type Store struct {
	mut     sync.RWMutex
	devices map[string]models.DeviceMetrics
}

func New(filePath string) *Store {
	return &Store{
		devices: loadDeviceSet(filePath),
	}
}

func loadDeviceSet(filePath string) map[string]models.DeviceMetrics {
	f, err := os.Open(filePath)
	if err != nil {
		log.Fatalln("Could not open file for "+filePath, err)
		return nil
	}
	defer f.Close()

	reader := csv.NewReader(f)

	if _, err := reader.Read(); err != nil {
		log.Fatalln("Could not read header: %w", err)
		return nil
	}

	deviceMap := map[string]models.DeviceMetrics{}
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		deviceMap[record[0]] = models.DeviceMetrics{}
	}

	return deviceMap
}

func (s *Store) Get(deviceID string) (models.DeviceMetrics, bool) {
	s.mut.RLock()
	device, ok := s.devices[deviceID]
	s.mut.RUnlock()
	return device, ok
}

func (s *Store) Update(deviceID string, fn func(models.DeviceMetrics) models.DeviceMetrics) bool {
	s.mut.Lock()
	device, ok := s.devices[deviceID]
	if ok {
		s.devices[deviceID] = fn(device)
	}
	s.mut.Unlock()
	return ok
}
