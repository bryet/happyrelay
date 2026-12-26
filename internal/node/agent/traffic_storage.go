package agent

import (
	"errors"
	"time"

	"happyrelay/pkg/diagnostics"
)

const (
	trafficJournalLimit  = 2 << 20
	trafficBacklogLimit  = 16384
	trafficStorageFloor  = 64 << 20
	trafficStorageResume = 128 << 20
	trafficAckTimeout    = 90 * time.Second
)

type trafficSpace struct {
	available           uint64
	inodes              uint64
	hasInodes, readOnly bool
}
type trafficStorageHealth struct {
	checkedAt           time.Time
	pendingSince        time.Time
	Allowed             bool
	Reason              string
	Available           uint64
	AvailableInodes     uint64
	JournalBytes        int
	CheckedAtMS         int64
	LastDurableMS       int64
	DurabilityUncertain bool
}

type trafficControl struct {
	connectedAt time.Time
	denied      bool
}

func (j *trafficJournal) controlConnected() {
	j.control.Store(&trafficControl{connectedAt: time.Now()})
}

func (j *trafficJournal) controlDisconnected() {
	j.control.Store(nil)
}

func (j *trafficJournal) controlDenied() {
	j.control.Store(&trafficControl{denied: true})
}

func (j *trafficJournal) admission(s *trafficStorageHealth) (bool, string) {
	if s == nil {
		return false, "uninitialized"
	}
	if !s.Allowed {
		return false, s.Reason
	}
	if time.Since(s.checkedAt) > 10*time.Second {
		return false, "storage_health_stale"
	}
	// The batch stays durable across outages. Start its ACK timeout when
	// both the batch and an authenticated control session are available.
	if control := j.control.Load(); control != nil {
		if control.denied {
			return false, "control_denied"
		}
		if !s.pendingSince.IsZero() && time.Since(s.pendingSince) >= trafficAckTimeout && time.Since(control.connectedAt) >= trafficAckTimeout {
			return false, "pending_ack_stalled"
		}
	}
	return true, s.Reason
}

// Only the checkpoint/ACK owner probes the filesystem. Business admission
// reads atomic snapshots and never waits for journal I/O or its mutex.
func (j *trafficJournal) allowNewTraffic() bool {
	if j == nil {
		return false
	}
	allowed, _ := j.admission(j.health.Load())
	return allowed
}
func (j *trafficJournal) refreshStorage(size int, writeErr error) {
	probe := j.spaceProbe
	if probe == nil {
		probe = trafficFilesystemSpace
	}
	space, err := probe(j.path)
	now := time.Now()
	s := &trafficStorageHealth{checkedAt: now, pendingSince: j.pendingSince, Available: space.available, AvailableInodes: space.inodes, JournalBytes: size, CheckedAtMS: now.UnixMilli(), LastDurableMS: 0, DurabilityUncertain: j.durabilityUncertain}
	if !j.lastDurable.IsZero() {
		s.LastDurableMS = j.lastDurable.UnixMilli()
	}
	if err == nil {
		if space.available < trafficStorageFloor || (space.hasInodes && space.inodes < 128) {
			j.diskProtected = true
		}
		if space.available >= trafficStorageResume && (!space.hasInodes || space.inodes >= 256) {
			j.diskProtected = false
		}
	}
	switch {
	case j.ownerBlocked:
		s.Reason = "ledger_owner_mismatch"
	case writeErr != nil:
		s.Reason = "journal_write_failed"
		var committed journalCommitError
		if errors.As(writeErr, &committed) {
			s.Reason = "journal_commit_uncertain"
		}
	case j.writeFailed:
		s.Reason = "journal_write_failed"
	case err != nil:
		s.Reason = "storage_probe_failed"
	case space.readOnly:
		s.Reason = "storage_read_only"
	case space.available < trafficStorageFloor:
		s.Reason = "storage_free_space_low"
	case space.hasInodes && space.inodes < 128:
		s.Reason = "storage_inodes_low"
	case j.diskProtected:
		s.Reason = "storage_recovery_reserve_low"
	case size >= trafficJournalLimit*3/4:
		s.Reason = "journal_size_protection"
	case len(j.state.Backlog) >= trafficBacklogLimit*3/4:
		s.Reason = "journal_key_protection"
	default:
		s.Allowed = true
		s.Reason = "healthy"
	}
	j.health.Store(s)
}
func (j *trafficJournal) storageStats() diagnostics.TrafficStorageStats {
	if j == nil {
		return diagnostics.TrafficStorageStats{Reason: "unavailable"}
	}
	s := j.health.Load()
	if s == nil {
		return diagnostics.TrafficStorageStats{Reason: "uninitialized"}
	}
	allowed, reason := j.admission(s)
	return diagnostics.TrafficStorageStats{AdmissionAllowed: allowed, Reason: reason, AvailableBytes: s.Available, AvailableInodes: s.AvailableInodes, JournalBytes: s.JournalBytes, CheckedAtMS: s.CheckedAtMS, LastDurableMS: s.LastDurableMS, DurabilityUncertain: s.DurabilityUncertain, MinFreeBytes: trafficStorageFloor, ResumeFreeBytes: trafficStorageResume, JournalLimitBytes: trafficJournalLimit}
}
