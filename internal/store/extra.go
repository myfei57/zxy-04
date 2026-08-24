package store

import (
	"time"
)

// DevicesInGroupAndRegion returns active devices of a group inside a region.
func (s *State) DevicesInGroupAndRegion(groupID, regionID string) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.GroupID == groupID && device.RegionID == regionID {
			out = append(out, device)
		}
	}
	return out
}

// TaskForDevice returns the delivery task of a device.
func (s *State) TaskForDevice(deviceID string) (*DeliveryTask, bool) {
	return s.Task(deviceID)
}

// TaskForDeviceBatch returns the delivery task of a device in a batch.
func (s *State) TaskForDeviceBatch(deviceID, batchID string) (*DeliveryTask, bool) {
	task, ok := s.Task(deviceID)
	if !ok || task.BatchID != batchID {
		return nil, false
	}
	return task, true
}

// DevicesByPrefix returns devices whose id starts with a prefix.
func (s *State) DevicesByPrefix(prefix string) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if len(prefix) == 0 || len(device.ID) >= len(prefix) && device.ID[:len(prefix)] == prefix {
			out = append(out, device)
		}
	}
	return out
}

// UnackedDevicesForBatch returns active group devices without an acked task
// for the batch.
func (s *State) UnackedDevicesForBatch(batch *RolloutBatch) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.DevicesInGroup(batch.GroupID) {
		if device.RegionID != batch.RegionID || device.Status != DeviceActive {
			continue
		}
		task, ok := s.TaskForDeviceBatch(device.ID, batch.ID)
		if ok && task.Status == TaskAcked {
			continue
		}
		out = append(out, device)
	}
	return out
}

// EffectiveVersion returns the currently effective config version.
func (s *State) EffectiveVersion() (*ConfigVersion, bool) {
	for _, version := range s.ConfigVersions() {
		if version.Effective {
			return version, true
		}
	}
	return nil, false
}

// ConfirmedDevices returns devices that confirmed at least one config.
func (s *State) ConfirmedDevices() []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.ConfirmedVersion > 0 {
			out = append(out, device)
		}
	}
	return out
}

// VersionCount returns the total number of config versions.
func (s *State) VersionCount() int {
	return len(s.ConfigVersions())
}

// DeviceCount returns the total number of devices.
func (s *State) DeviceCount() int {
	return len(s.Devices())
}

// BatchCount returns the total number of rollout batches.
func (s *State) BatchCount() int {
	return len(s.Batches())
}

// TaskCount returns the total number of delivery tasks.
func (s *State) TaskCount() int {
	return len(s.Tasks())
}

// ReceiptCount returns the total number of receipts.
func (s *State) ReceiptCount() int {
	return len(s.Receipts())
}

// GroupCount returns the total number of fleet groups.
func (s *State) GroupCount() int {
	return len(s.Groups())
}

// RegionCount returns the total number of regions.
func (s *State) RegionCount() int {
	return len(s.Regions())
}

// HealthCount returns the total number of health states.
func (s *State) HealthCount() int {
	return len(s.HealthStates())
}

// HealthAgeSeconds returns the age of the latest heartbeat in seconds.
func (s *State) HealthAgeSeconds(deviceID string) int {
	health, ok := s.Health(deviceID)
	if !ok {
		return -1
	}
	last, err := time.Parse(time.RFC3339, health.LastSeen)
	if err != nil {
		return -1
	}
	return int(time.Since(last).Seconds())
}
