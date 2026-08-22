package store

// DevicesInGroup returns devices belonging to a fleet group.
func (s *State) DevicesInGroup(groupID string) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.GroupID == groupID {
			out = append(out, device)
		}
	}
	return out
}

// DevicesByRegion returns devices in a region.
func (s *State) DevicesByRegion(regionID string) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.RegionID == regionID {
			out = append(out, device)
		}
	}
	return out
}

// ActiveDevices returns devices in the active lifecycle state.
func (s *State) ActiveDevices() []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.Status == DeviceActive {
			out = append(out, device)
		}
	}
	return out
}

// DevicesByStatus returns devices filtered by lifecycle state.
func (s *State) DevicesByStatus(status string) []*Device {
	out := make([]*Device, 0)
	for _, device := range s.Devices() {
		if device.Status == status {
			out = append(out, device)
		}
	}
	return out
}

// TasksForBatch returns delivery tasks of one rollout batch.
func (s *State) TasksForBatch(batchID string) []*DeliveryTask {
	out := make([]*DeliveryTask, 0)
	for _, task := range s.Tasks() {
		if task.BatchID == batchID {
			out = append(out, task)
		}
	}
	return out
}

// TasksByStatus returns delivery tasks in a given state.
func (s *State) TasksByStatus(status string) []*DeliveryTask {
	out := make([]*DeliveryTask, 0)
	for _, task := range s.Tasks() {
		if task.Status == status {
			out = append(out, task)
		}
	}
	return out
}

// PendingTasks returns tasks still waiting to be assigned.
func (s *State) PendingTasks() []*DeliveryTask {
	return s.TasksByStatus(TaskPending)
}

// FailedTasks returns tasks that failed and may be retried.
func (s *State) FailedTasks() []*DeliveryTask {
	return s.TasksByStatus(TaskFailed)
}

// ReceiptsForDevice returns the latest receipt of a device.
func (s *State) ReceiptsForDevice(deviceID string) (*Receipt, bool) {
	return s.Receipt(deviceID)
}

// PublishedVersions returns config versions that were published.
func (s *State) PublishedVersions() []*ConfigVersion {
	out := make([]*ConfigVersion, 0)
	for _, version := range s.ConfigVersions() {
		if version.Status == VersionPublished {
			out = append(out, version)
		}
	}
	return out
}

// BatchesByStatus returns rollout batches in a given state.
func (s *State) BatchesByStatus(status string) []*RolloutBatch {
	out := make([]*RolloutBatch, 0)
	for _, batch := range s.Batches() {
		if batch.Status == status {
			out = append(out, batch)
		}
	}
	return out
}

// AuditByEvent returns audit entries for one event.
func (s *State) AuditByEvent(event string) []AuditEntry {
	out := make([]AuditEntry, 0)
	for _, entry := range s.Audit() {
		if entry.Event == event {
			out = append(out, entry)
		}
	}
	return out
}

// AuditCount returns the number of audit entries.
func (s *State) AuditCount() int {
	return len(s.Audit())
}
