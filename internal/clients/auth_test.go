// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package clients

import (
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/claims"
)

func TestIsServicePrincipal(t *testing.T) {
	testCases := []struct {
		name   string
		claims claims.Claims
		want   bool
	}{
		{
			name:   "app identity type",
			claims: claims.Claims{IdType: "app"},
			want:   true,
		},
		{
			name:   "user identity type",
			claims: claims.Claims{IdType: "user", Scopes: "user_impersonation"},
			want:   false,
		},
		{
			name:   "legacy service principal token",
			claims: claims.Claims{Scopes: "Application.Read.All"},
			want:   true,
		},
		{
			name:   "legacy user token",
			claims: claims.Claims{Scopes: "openid profile User.Read"},
			want:   false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := isServicePrincipal(&testCase.claims); got != testCase.want {
				t.Fatalf("isServicePrincipal() = %t, want %t", got, testCase.want)
			}
		})
	}
}
