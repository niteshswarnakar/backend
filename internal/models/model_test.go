package models

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestNewID(t *testing.T) {
	id := NewID()
	if id == "" {
		t.Error("Expected non-empty ID")
	}

	logrus.Info(id)
}
