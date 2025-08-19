package models

import "github.com/coreos/go-oidc/v3/oidc"

type (
	RoleName   = string
	ProjectID  = string
	ProjectURL = string
	Role       = map[RoleName]map[ProjectID]ProjectURL
)

type ZitadelUserInfo struct {
	oidc.UserInfo
	// Parsed from "urn:zitadel:iam:org:project:roles", which has following content example: { "admin": { "projectId": "url" } }
	Role Role `json:"urn:zitadel:iam:org:project:roles"`
}

// RolesInProjectID returns a slice of role associated with a ZitadelUserInfo in a project
func (ui *ZitadelUserInfo) RolesInProjectID(projectID string) []string {
	roles := []string{}

	for role, project := range ui.Role {
		if ok := project[projectID]; ok != "" {
			roles = append(roles, role)
		}
	}

	return roles
}
