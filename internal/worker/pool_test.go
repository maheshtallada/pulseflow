package worker

import (
	"testing"

	"github.com/maheshtallada/pulseflow/internal/models"
)

func TestExecuteEcho(t *testing.T) {
	got, err := execute(models.TypeEcho, "ping")
	if err != nil || got != "ping" {
		t.Fatalf("echo: got %q err %v", got, err)
	}
}

func TestExecuteHash(t *testing.T) {
	got, err := execute(models.TypeHash, "abc")
	if err != nil || len(got) != 64 {
		t.Fatalf("hash: got %q err %v", got, err)
	}
}

func TestParseSleepMS(t *testing.T) {
	ms, err := parseSleepMS("100")
	if err != nil || ms != 100 {
		t.Fatalf("parseSleepMS: %d %v", ms, err)
	}
}
