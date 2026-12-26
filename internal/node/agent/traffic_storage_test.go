package agent

import (
	"testing"
	"testing/synctest"
	"time"

	"happyrelay/pkg/protocol"
)

func TestTrafficAdmissionDuringControlOutage(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		j, err := openTrafficJournal(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer j.close()
		available := uint64(trafficStorageResume)
		j.spaceProbe = func(string) (trafficSpace, error) {
			return trafficSpace{available: available}, nil
		}
		checkpoint := func(bytes uint64) {
			t.Helper()
			if err := j.checkpoint([]protocol.TrafficStatItem{{RuleID: 1, Bytes: bytes}}); err != nil {
				t.Fatal(err)
			}
		}
		checkAdmission := func(want bool, reason string) {
			t.Helper()
			stats := j.storageStats()
			if j.allowNewTraffic() != want || stats.AdmissionAllowed != want || stats.Reason != reason {
				t.Fatalf("want allowed=%t, reason=%s, got %+v", want, reason, stats)
			}
		}

		j.controlConnected()
		checkpoint(10)
		first := j.pending()
		j.controlDisconnected()
		time.Sleep(5 * time.Minute)
		checkAdmission(false, "storage_health_stale")
		checkpoint(20)
		checkAdmission(true, "healthy")
		available = 0
		checkpoint(30)
		checkAdmission(false, "storage_free_space_low")
		available = trafficStorageResume
		checkpoint(40)
		checkAdmission(true, "healthy")

		j.controlDenied()
		checkAdmission(false, "control_denied")
		j.controlConnected()
		checkAdmission(true, "healthy")
		time.Sleep(trafficAckTimeout)
		checkpoint(0)
		checkAdmission(false, "pending_ack_stalled")
		if err := j.acknowledge(protocol.TrafficAckPayload{Stream: first.Stream, Sequence: first.Sequence}); err != nil {
			t.Fatal(err)
		}
		checkpoint(0)
		checkAdmission(true, "healthy")
		next := j.pending()
		if next == nil || next.Sequence != first.Sequence+1 || len(next.Stats) != 1 || next.Stats[0].Bytes != 90 {
			t.Fatalf("unexpected offline backlog after acknowledgement: %+v", next)
		}
	})
}
