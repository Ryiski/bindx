package models

import "testing"

func TestRoleValid(t *testing.T) {
	tests := []struct {
		role  Role
		valid bool
	}{
		{RoleAdmin, true},
		{RoleOperator, true},
		{RoleViewer, true},
		{Role("superuser"), false},
		{Role(""), false},
	}

	for _, tt := range tests {
		if got := tt.role.Valid(); got != tt.valid {
			t.Errorf("Role(%q).Valid() = %v, want %v", tt.role, got, tt.valid)
		}
	}
}

func TestZoneTypeValid(t *testing.T) {
	tests := []struct {
		zt    ZoneType
		valid bool
	}{
		{ZoneTypeMaster, true},
		{ZoneTypeSlave, true},
		{ZoneTypeForward, true},
		{ZoneTypeStub, true},
		{ZoneType("hint"), false},
		{ZoneType(""), false},
	}

	for _, tt := range tests {
		if got := tt.zt.Valid(); got != tt.valid {
			t.Errorf("ZoneType(%q).Valid() = %v, want %v", tt.zt, got, tt.valid)
		}
	}
}

func TestRecordTypeValid(t *testing.T) {
	tests := []struct {
		rt    RecordType
		valid bool
	}{
		{RecordTypeA, true},
		{RecordTypeAAAA, true},
		{RecordTypeCNAME, true},
		{RecordTypeMX, true},
		{RecordTypeTXT, true},
		{RecordTypeNS, true},
		{RecordTypeSRV, true},
		{RecordTypePTR, true},
		{RecordTypeCAA, true},
		{RecordTypeTLSA, true},
		{RecordType("SOA"), false},
		{RecordType(""), false},
	}

	for _, tt := range tests {
		if got := tt.rt.Valid(); got != tt.valid {
			t.Errorf("RecordType(%q).Valid() = %v, want %v", tt.rt, got, tt.valid)
		}
	}
}
