package interceptor

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/ViDengue/interceptor/models"
	"github.com/coreos/go-oidc/v3/oidc"
)

func TestCreateZitadelInterceptor(t *testing.T) {
	rawClaims := []byte(`{
	  "email": "road.runner@zitadel.com",
	  "email_verified": true,
	  "family_name": "Runner",
	  "given_name": "Road",
	  "locale": "en",
	  "name": "Road Runner",
	  "preferred_username": "road.runner@...asd.zitadel.cloud",
	  "sub": "166.....729",
	  "profile": "Runner Road",
	  "updated_at": 1655467738,
	  "urn:zitadel:iam:user:metadata": {
	    "ContractNumber": "MTIzNA"
	  },
	  "urn:zitadel:iam:org:project:roles": {
	    "interceptor": {
	      "admin": "admin.localhost"
	    }
	  }
	}`)

	interceptor := NewAuthInterceptor[models.ZitadelUserInfo](&oidc.Provider{})

	claims := &models.ZitadelUserInfo{}

	err := json.Unmarshal(rawClaims, claims)
	if err != nil {
		t.Error("Cannot unmarshal user info")
	}

	ctx := context.WithValue(context.Background(), UserInfoKey, claims)

	parsed, ok := interceptor.Context(ctx)
	if !ok {
		t.Error("Cannot parse user info")
	}

	if parsed.Email != "road.runner@zitadel.com" {
		t.Errorf("Unexpected result from Context, [Email]: %#v", parsed.Email)
	}

	if parsed.EmailVerified != true {
		t.Errorf("Unexpected result from Context, [EmailVerified]: %#v", parsed.EmailVerified)
	}

	if parsed.Profile != "Runner Road" {
		t.Errorf("Unexpected result from Context, [Profile]: %#v", parsed.EmailVerified)
	}

	if parsed.Subject != "166.....729" {
		t.Errorf("Unexpected result from Context, [Subject]: %#v", parsed.Subject)
	}

	expectedRoles := models.Role{
		"interceptor": {
			"admin": "admin.localhost",
		},
	}
	if !reflect.DeepEqual(expectedRoles, parsed.Role) {
		t.Errorf("Unexpected result from Context, [Role]: %#v", parsed.Role)
	}
}
