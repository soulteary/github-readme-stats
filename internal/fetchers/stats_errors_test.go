package fetchers

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/soulteary/github-readme-stats/internal/common"
)

func TestStatsGraphQLError(t *testing.T) {
	if err := statsGraphQLError(&GraphQLResponse{}); err != nil {
		t.Fatalf("successful response produced an error: %v", err)
	}

	for _, tc := range []struct {
		name     string
		response string
		wantType string
		want     string
	}{
		{
			name:     "missing user",
			response: `{"errors":[{"type":"NOT_FOUND","message":"User could not be resolved."}]}`,
			wantType: common.ErrorTypeUserNotFound,
			want:     "User could not be resolved.",
		},
		{
			name:     "first line",
			response: `{"errors":[{"type":"UPSTREAM","message":"Service unavailable\ninternal details"}]}`,
			wantType: "UPSTREAM",
			want:     "Service unavailable",
		},
		{
			name:     "long first line",
			response: `{"errors":[{"type":"UPSTREAM","message":"` + strings.Repeat("x", 95) + `"}]}`,
			wantType: "UPSTREAM",
			want:     strings.Repeat("x", 90),
		},
		{
			name:     "empty message",
			response: `{"errors":[{"type":"UPSTREAM","message":""}]}`,
			wantType: common.ErrorTypeGraphQLError,
			want:     "Something went wrong while trying to retrieve the stats data using the GraphQL API.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var response GraphQLResponse
			if err := json.Unmarshal([]byte(tc.response), &response); err != nil {
				t.Fatal(err)
			}
			err := statsGraphQLError(&response)
			var got *common.CustomError
			if !errors.As(err, &got) || got.Type != tc.wantType || got.Message != tc.want {
				t.Fatalf("got %#v, want type %q and message %q", err, tc.wantType, tc.want)
			}
		})
	}
}
