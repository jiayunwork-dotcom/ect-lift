package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"ect-lift/internal/config"
)

func sampleCase() *config.Case {
	return &config.Case{
		Name: "snap-test",
		Coil: config.Coil{
			FrequencyHz:    1e6,
			LiftOffMM:      1.0,
			RadiusMM:       8.0,
			Turns:          100,
			L0H:            2e-4,
			K0:             0.35,
			CouplingCharMM: 2.0,
		},
		Material: config.Material{
			ConductivitySM:       3.5e7,
			RelativePermeability: 1,
			ThicknessMM:          3.0,
		},
		Defect: config.Defect{SlotDepthMM: 0.8},
	}
}

func TestWriteReadSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.json")
	cases := []*config.Case{sampleCase()}
	if err := WriteFile(path, cases); err != nil {
		t.Fatalf("WriteFile() = %v", err)
	}
	f, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() = %v", err)
	}
	if len(f.Records) != 1 {
		t.Fatalf("records = %d, want 1", len(f.Records))
	}
	rec, ok := FindRecord(f, "snap-test")
	if !ok || rec.Re <= 0 {
		t.Fatalf("FindRecord() ok=%v rec=%+v", ok, rec)
	}
}

func TestVerifyFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "verify.json")
	cases := []*config.Case{sampleCase()}
	if err := WriteFile(path, cases); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, cases, 1e-12); err != nil {
		t.Fatalf("VerifyFile() = %v", err)
	}
}

func TestCompareRecordsDetectsDrift(t *testing.T) {
	a, err := ComputeRecord(sampleCase())
	if err != nil {
		t.Fatal(err)
	}
	b := a
	b.Re += 0.01
	diffs := CompareRecords(a, b, 1e-9)
	if len(diffs) == 0 {
		t.Fatal("CompareRecords() expected drift")
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "snap.json")
	if err := WriteFile(path, []*config.Case{sampleCase()}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Stat() = %v", err)
	}
}
