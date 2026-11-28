package agent

import "testing"

func TestCPUUsageRollingAverages(t *testing.T) {
	var usage cpuUsage
	if _, _, available := usage.averages(); available {
		t.Fatal("CPU usage should be unavailable before the first sample")
	}

	usage.add(20)
	checkCPUAverages(t, &usage, 20, 20)
	for range cpuShortWindow - 1 {
		usage.add(20)
	}
	checkCPUAverages(t, &usage, 20, 20)

	for range cpuLongWindow - cpuShortWindow {
		usage.add(80)
	}
	checkCPUAverages(t, &usage, 80, 76)

	usage.add(100)
	checkCPUAverages(t, &usage, 80, 76)

	for range cpuShortWindow - 1 {
		usage.add(100)
	}
	checkCPUAverages(t, &usage, 100, 81)
}

func checkCPUAverages(t *testing.T, usage *cpuUsage, want1, want15 uint8) {
	t.Helper()
	got1, got15, available := usage.averages()
	if !available || got1 != want1 || got15 != want15 {
		t.Fatalf("averages = (%d, %d, %v), want (%d, %d, true)", got1, got15, available, want1, want15)
	}
}
