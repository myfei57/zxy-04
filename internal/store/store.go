package store

import (
	"path/filepath"
	"sort"
	"sync"
)

// State is the central in-memory + file-backed registry.
type State struct {
	mu       sync.RWMutex
	root     string
	devices  map[string]*Device
	versions map[string]*ConfigVersion
	batches  map[string]*RolloutBatch
	tasks    map[string]*DeliveryTask
	receipts map[string]*Receipt
	groups   map[string]*FleetGroup
	regions  map[string]*Region
	health   map[string]*HealthState
	metrics  *RolloutMetrics
	audit    []AuditEntry
}

// NewState creates a State rooted at dir.
func NewState(dir string) *State {
	return &State{
		root:     dir,
		devices:  make(map[string]*Device),
		versions: make(map[string]*ConfigVersion),
		batches:  make(map[string]*RolloutBatch),
		tasks:    make(map[string]*DeliveryTask),
		receipts: make(map[string]*Receipt),
		groups:   make(map[string]*FleetGroup),
		regions:  make(map[string]*Region),
		health:   make(map[string]*HealthState),
		metrics:  &RolloutMetrics{},
	}
}

func (s *State) PutDevice(device *Device) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices[device.ID] = device
	return SaveJSON(filepath.Join(s.root, "devices", device.ID+".json"), device)
}

func (s *State) Device(id string) (*Device, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	device, ok := s.devices[id]
	return device, ok
}

func (s *State) Devices() []*Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Device, 0, len(s.devices))
	for _, device := range s.devices {
		out = append(out, device)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *State) PutConfigVersion(version *ConfigVersion) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.versions[version.ID] = version
	return SaveJSON(filepath.Join(s.root, "versions", version.ID+".json"), version)
}

func (s *State) ConfigVersion(number int64) (*ConfigVersion, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, version := range s.versions {
		if version.Version == number {
			return version, true
		}
	}
	return nil, false
}

func (s *State) ConfigVersions() []*ConfigVersion {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*ConfigVersion, 0, len(s.versions))
	for _, version := range s.versions {
		out = append(out, version)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out
}

// RemoveConfigVersion drops a config version from the registry.
func (s *State) RemoveConfigVersion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.versions, id)
	return nil
}

func (s *State) NextConfigVersion() int64 {
	next := int64(1)
	for _, version := range s.ConfigVersions() {
		if version.Version >= next {
			next = version.Version + 1
		}
	}
	return next
}

func (s *State) PutBatch(batch *RolloutBatch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[batch.ID] = batch
	return SaveJSON(filepath.Join(s.root, "batches", batch.ID+".json"), batch)
}

func (s *State) Batch(id string) (*RolloutBatch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	batch, ok := s.batches[id]
	return batch, ok
}

func (s *State) Batches() []*RolloutBatch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*RolloutBatch, 0, len(s.batches))
	for _, batch := range s.batches {
		out = append(out, batch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out
}

func (s *State) PutTask(task *DeliveryTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.DeviceID] = task
	_ = SaveJSON(filepath.Join(s.root, "tasks", task.DeviceID+".json"), task)
}

func (s *State) Task(deviceID string) (*DeliveryTask, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[deviceID]
	return task, ok
}

func (s *State) Tasks() []*DeliveryTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*DeliveryTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		out = append(out, task)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeviceID < out[j].DeviceID })
	return out
}

func (s *State) PutReceipt(receipt *Receipt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.receipts[receipt.DeviceID] = receipt
	return SaveJSON(filepath.Join(s.root, "receipts", receipt.DeviceID+".json"), receipt)
}

func (s *State) Receipt(deviceID string) (*Receipt, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	receipt, ok := s.receipts[deviceID]
	return receipt, ok
}

func (s *State) Receipts() []*Receipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Receipt, 0, len(s.receipts))
	for _, receipt := range s.receipts {
		out = append(out, receipt)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeviceID < out[j].DeviceID })
	return out
}

func (s *State) PutGroup(group *FleetGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.groups[group.ID] = group
	return SaveJSON(filepath.Join(s.root, "groups", group.ID+".json"), group)
}

func (s *State) Group(id string) (*FleetGroup, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	group, ok := s.groups[id]
	return group, ok
}

func (s *State) Groups() []*FleetGroup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*FleetGroup, 0, len(s.groups))
	for _, group := range s.groups {
		out = append(out, group)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *State) PutRegion(region *Region) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.regions[region.ID] = region
	return SaveJSON(filepath.Join(s.root, "regions", region.ID+".json"), region)
}

func (s *State) Region(id string) (*Region, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	region, ok := s.regions[id]
	return region, ok
}

func (s *State) Regions() []*Region {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Region, 0, len(s.regions))
	for _, region := range s.regions {
		out = append(out, region)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *State) PutHealth(health *HealthState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.health[health.DeviceID] = health
	return SaveJSON(filepath.Join(s.root, "health", health.DeviceID+".json"), health)
}

func (s *State) Health(deviceID string) (*HealthState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	health, ok := s.health[deviceID]
	return health, ok
}

func (s *State) HealthStates() []*HealthState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*HealthState, 0, len(s.health))
	for _, health := range s.health {
		out = append(out, health)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeviceID < out[j].DeviceID })
	return out
}

func (s *State) AppendAudit(entry AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append(s.audit, entry)
}

func (s *State) ReplaceAudit(entries []AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audit = append([]AuditEntry(nil), entries...)
}

func (s *State) Audit() []AuditEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]AuditEntry, len(s.audit))
	copy(out, s.audit)
	return out
}

func (s *State) SetMetrics(metrics *RolloutMetrics) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metrics = metrics
}

func (s *State) Metrics() *RolloutMetrics {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := *s.metrics
	return &cp
}

// Save persists the registry to disk.
func (s *State) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	payload := map[string]any{
		"devices":  s.devices,
		"versions": s.versions,
		"batches":  s.batches,
		"tasks":    s.tasks,
		"receipts": s.receipts,
		"groups":   s.groups,
		"regions":  s.regions,
		"health":   s.health,
		"metrics":  s.metrics,
	}
	return SaveJSON(filepath.Join(s.root, "state.json"), payload)
}

// Load restores previously saved state.
func (s *State) Load() error {
	payload := struct {
		Devices  map[string]*Device             `json:"devices"`
		Versions map[string]*ConfigVersion      `json:"versions"`
		Batches  map[string]*RolloutBatch       `json:"batches"`
		Tasks    map[string]*DeliveryTask       `json:"tasks"`
		Receipts map[string]*Receipt            `json:"receipts"`
		Groups   map[string]*FleetGroup         `json:"groups"`
		Regions  map[string]*Region             `json:"regions"`
		Health   map[string]*HealthState        `json:"health"`
		Metrics  *RolloutMetrics                `json:"metrics"`
	}{}
	if err := LoadJSON(filepath.Join(s.root, "state.json"), &payload); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, device := range payload.Devices {
		s.devices[id] = device
	}
	for id, version := range payload.Versions {
		s.versions[id] = version
	}
	for id, batch := range payload.Batches {
		s.batches[id] = batch
	}
	for id, task := range payload.Tasks {
		s.tasks[id] = task
	}
	for id, receipt := range payload.Receipts {
		s.receipts[id] = receipt
	}
	for id, group := range payload.Groups {
		s.groups[id] = group
	}
	for id, region := range payload.Regions {
		s.regions[id] = region
	}
	for id, health := range payload.Health {
		s.health[id] = health
	}
	if payload.Metrics != nil {
		s.metrics = payload.Metrics
	}
	return nil
}
