// Copyright (c) 2022 Snowflake Computing Inc. All rights reserved.

package gosnowflake

import (
	"regexp"
	"testing"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestNewUUID(t *testing.T) {
	u := NewUUID()
	s := u.String()
	if !uuidPattern.MatchString(s) {
		t.Errorf("NewUUID() = %q, want RFC4122 format xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", s)
	}
}

func TestNewUUIDUnique(t *testing.T) {
	a := NewUUID()
	b := NewUUID()
	if a == b {
		t.Error("NewUUID() returned the same UUID twice")
	}
}

func TestParseUUIDRoundTrip(t *testing.T) {
	original := "550e8400-e29b-41d4-a716-446655440000"
	u := ParseUUID(original)
	got := u.String()
	if got != original {
		t.Errorf("ParseUUID(%q).String() = %q, want %q", original, got, original)
	}
}

func TestNilUUID(t *testing.T) {
	got := nilUUID.String()
	want := "00000000-0000-0000-0000-000000000000"
	if got != want {
		t.Errorf("nilUUID.String() = %q, want %q", got, want)
	}
}
