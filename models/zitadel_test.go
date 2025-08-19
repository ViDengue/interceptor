package models

import (
	"reflect"
	"testing"
)

func TestZitadelRoleInProjectID(t *testing.T) {
	userInfo := ZitadelUserInfo{
		Role: map[RoleName]map[ProjectID]ProjectURL{
			"admin": {
				"1": "1.domain",
				"2": "2.domain",
			},
			"guest": {
				"1": "1.domain",
				"3": "3.domain",
			},
		},
	}

	if roles := userInfo.RolesInProjectID("2"); !reflect.DeepEqual(roles, []string{"admin"}) {
		t.Errorf("Unexpected result from RolesInProjectID: %#v", roles)
	}

	if roles := userInfo.RolesInProjectID("3"); !reflect.DeepEqual(roles, []string{"guest"}) {
		t.Errorf("Unexpected result from RolesInProjectID: %#v", roles)
	}

	if roles := userInfo.RolesInProjectID("1"); !reflect.DeepEqual(roles, []string{"admin", "guest"}) {
		t.Errorf("Unexpected result from RolesInProjectID: %#v", roles)
	}

	if roles := userInfo.RolesInProjectID("nonexistent"); !reflect.DeepEqual(roles, []string{}) {
		t.Errorf("Unexpected result from RolesInProjectID: %#v", roles)
	}
}
