// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

// Package users contains the boilerplate v2 endpoints for the users API group.
package users

import (
	"net/http"

	"gitea.dev/modules/web"
	"gitea.dev/routers/api/v2/shared"
)

// Routes lists the endpoints of the users API group.
var Routes = []shared.RESTRoute{
	{Method: "GET", Path: "/user", Endpoints: []string{"users.getAuthenticated"}},
	{Method: "PATCH", Path: "/user", Endpoints: []string{"users.updateAuthenticated"}},
	{Method: "GET", Path: "/user/blocks", Endpoints: []string{"users.listBlockedByAuthenticated", "users.listBlockedByAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/blocks/{username}", Endpoints: []string{"users.unblock"}},
	{Method: "GET", Path: "/user/blocks/{username}", Endpoints: []string{"users.checkBlocked"}},
	{Method: "PUT", Path: "/user/blocks/{username}", Endpoints: []string{"users.block"}},
	{Method: "PATCH", Path: "/user/email/visibility", Endpoints: []string{"users.setPrimaryEmailVisibilityForAuthenticated", "users.setPrimaryEmailVisibilityForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/emails", Endpoints: []string{"users.deleteEmailForAuthenticated", "users.deleteEmailForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/emails", Endpoints: []string{"users.listEmailsForAuthenticated", "users.listEmailsForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/emails", Endpoints: []string{"users.addEmailForAuthenticated", "users.addEmailForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/followers", Endpoints: []string{"users.listFollowersForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/following", Endpoints: []string{"users.listFollowedByAuthenticated", "users.listFollowedByAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/following/{username}", Endpoints: []string{"users.unfollow"}},
	{Method: "GET", Path: "/user/following/{username}", Endpoints: []string{"users.checkPersonIsFollowedByAuthenticated"}},
	{Method: "PUT", Path: "/user/following/{username}", Endpoints: []string{"users.follow"}},
	{Method: "GET", Path: "/user/gpg_keys", Endpoints: []string{"users.listGpgKeysForAuthenticated", "users.listGpgKeysForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/gpg_keys", Endpoints: []string{"users.createGpgKeyForAuthenticated", "users.createGpgKeyForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/gpg_keys/{gpg_key_id}", Endpoints: []string{"users.deleteGpgKeyForAuthenticated", "users.deleteGpgKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/gpg_keys/{gpg_key_id}", Endpoints: []string{"users.getGpgKeyForAuthenticated", "users.getGpgKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/issue-fields", Endpoints: []string{"users.listIssueFieldsForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/issue-fields", Endpoints: []string{"users.createIssueFieldForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/issue-fields/{issue_field_id}", Endpoints: []string{"users.deleteIssueFieldForAuthenticatedUser"}},
	{Method: "PATCH", Path: "/user/issue-fields/{issue_field_id}", Endpoints: []string{"users.updateIssueFieldForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/issue-types", Endpoints: []string{"users.listIssueTypesForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/issue-types", Endpoints: []string{"users.createIssueTypeForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/issue-types/{issue_type_id}", Endpoints: []string{"users.deleteIssueTypeForAuthenticatedUser"}},
	{Method: "PUT", Path: "/user/issue-types/{issue_type_id}", Endpoints: []string{"users.updateIssueTypeForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/keys", Endpoints: []string{"users.listPublicSshKeysForAuthenticated", "users.listPublicSshKeysForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/keys", Endpoints: []string{"users.createPublicSshKeyForAuthenticated", "users.createPublicSshKeyForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/keys/{key_id}", Endpoints: []string{"users.deletePublicSshKeyForAuthenticated", "users.deletePublicSshKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/keys/{key_id}", Endpoints: []string{"users.getPublicSshKeyForAuthenticated", "users.getPublicSshKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/public_emails", Endpoints: []string{"users.listPublicEmailsForAuthenticated", "users.listPublicEmailsForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/social_accounts", Endpoints: []string{"users.deleteSocialAccountForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/social_accounts", Endpoints: []string{"users.listSocialAccountsForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/social_accounts", Endpoints: []string{"users.addSocialAccountForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/ssh_signing_keys", Endpoints: []string{"users.listSshSigningKeysForAuthenticatedUser"}},
	{Method: "POST", Path: "/user/ssh_signing_keys", Endpoints: []string{"users.createSshSigningKeyForAuthenticatedUser"}},
	{Method: "DELETE", Path: "/user/ssh_signing_keys/{ssh_signing_key_id}", Endpoints: []string{"users.deleteSshSigningKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/ssh_signing_keys/{ssh_signing_key_id}", Endpoints: []string{"users.getSshSigningKeyForAuthenticatedUser"}},
	{Method: "GET", Path: "/user/{account_id}", Endpoints: []string{"users.getById"}},
	{Method: "GET", Path: "/users", Endpoints: []string{"users.list"}},
	{Method: "GET", Path: "/users/{username}", Endpoints: []string{"users.getByUsername"}},
	{Method: "POST", Path: "/users/{username}/attestations/bulk-list", Endpoints: []string{"users.listAttestationsBulk"}},
	{Method: "POST", Path: "/users/{username}/attestations/delete-request", Endpoints: []string{"users.deleteAttestationsBulk"}},
	{Method: "DELETE", Path: "/users/{username}/attestations/digest/{subject_digest}", Endpoints: []string{"users.deleteAttestationsBySubjectDigest"}},
	{Method: "DELETE", Path: "/users/{username}/attestations/{attestation_id}", Endpoints: []string{"users.deleteAttestationsById"}},
	{Method: "GET", Path: "/users/{username}/attestations/{subject_digest}", Endpoints: []string{"users.listAttestations"}},
	{Method: "GET", Path: "/users/{username}/followers", Endpoints: []string{"users.listFollowersForUser"}},
	{Method: "GET", Path: "/users/{username}/following", Endpoints: []string{"users.listFollowingForUser"}},
	{Method: "GET", Path: "/users/{username}/following/{target_user}", Endpoints: []string{"users.checkFollowingForUser"}},
	{Method: "GET", Path: "/users/{username}/gpg_keys", Endpoints: []string{"users.listGpgKeysForUser"}},
	{Method: "GET", Path: "/users/{username}/hovercard", Endpoints: []string{"users.getContextForUser"}},
	{Method: "GET", Path: "/users/{username}/keys", Endpoints: []string{"users.listPublicKeysForUser"}},
	{Method: "GET", Path: "/users/{username}/social_accounts", Endpoints: []string{"users.listSocialAccountsForUser"}},
	{Method: "GET", Path: "/users/{username}/ssh_signing_keys", Endpoints: []string{"users.listSshSigningKeysForUser"}},
}

// implemented maps a route to its controller. Routes without an entry keep
// using the shared echo fallback.
var implemented = map[string]http.HandlerFunc{
	"GET /user":              getAuthenticatedUser,
	"GET /user/blocks":       listBlockedUsers,
	"GET /user/emails":       listEmails,
	"GET /user/gpg_keys":     listGPGKeys,
	"GET /user/keys":         listPublicKeys,
	"GET /user/{account_id}": getUserByID,
	"GET /users":             listUsers,
	"GET /users/{username}":  getUserByUsername,
}

// Register adds the users API group routes to the router.
func Register(m *web.Router) {
	pending := make([]shared.RESTRoute, 0, len(Routes))
	for _, route := range Routes {
		if handler, ok := implemented[route.Method+" "+route.Path]; ok {
			m.Methods(route.Method, route.Path, handler)
			continue
		}
		pending = append(pending, route)
	}
	shared.Register(m, pending)
}
