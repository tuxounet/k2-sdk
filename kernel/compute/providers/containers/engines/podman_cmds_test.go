package engines

import (
	"reflect"
	"testing"
)

func TestParseOrphanCrunPIDs(t *testing.T) {
	runningID := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	orphanID := "e74650e8fd4bf1fcd4a8cc17e26b42e549abfcf9fd10618d75a9eb985f11bca0"
	nonRootOrphanID := "fcba786508fdccd4b699238f999d1e6870afc1e86def4f1a6f207bd095ed9314"

	psOutput := "" +
		"1931686       1 /usr/bin/crun --systemd-cgroup --log-format=json --log /run/containers/storage/overlay-containers/" + orphanID + "/userdata/oci-log create --bundle /var/lib/containers/storage/overlay-containers/" + orphanID + "/userdata " + orphanID + "\n" +
		"1931687       1 /usr/bin/crun --systemd-cgroup create " + runningID + "\n" +
		"1931688     450 /usr/bin/crun --systemd-cgroup create " + nonRootOrphanID + "\n" +
		"1931689       1 /usr/bin/conmon -c " + orphanID + "\n" +
		"1931690       1 grep crun " + orphanID + "\n"

	running := map[string]struct{}{
		runningID: {},
	}

	got := parseOrphanCrunPIDs(psOutput, running)
	want := []int{1931686}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseOrphanCrunPIDs() = %v, want %v", got, want)
	}
}
