package gcs_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stackshy/cloudemu/v2"
	gcpserver "github.com/stackshy/cloudemu/v2/server/gcp"
)

// TestGCSBucketNameValidation checks buckets.insert enforces GCS bucket naming:
// 3-63 chars of lowercase letters, digits, '-', '_' and '.', starting and
// ending with a letter or digit.
func TestGCSBucketNameValidation(t *testing.T) {
	cloudP := cloudemu.NewGCP()
	srv := gcpserver.New(gcpserver.Drivers{Storage: cloudP.GCS})

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tests := []struct {
		name       string
		bucket     string
		wantStatus int
	}{
		{"uppercase", "A_B", http.StatusBadRequest},
		{"too short", "ab", http.StatusBadRequest},
		{"too long", strings.Repeat("a", 64), http.StatusBadRequest},
		{"leading dash", "-abc", http.StatusBadRequest},
		{"trailing dot", "abc.", http.StatusBadRequest},
		{"leading underscore", "_abc", http.StatusBadRequest},
		{"invalid char", "ab$c", http.StatusBadRequest},
		{"min length", "abc", http.StatusOK},
		{"max length", strings.Repeat("b", 63), http.StatusOK},
		{"all allowed chars", "a1-b_c.d9", http.StatusOK},
		{"long dotted", strings.Repeat("c", 63) + "." + strings.Repeat("d", 63), http.StatusOK},
		{"dotted long component", "a." + strings.Repeat("e", 64), http.StatusBadRequest},
		{"dotted too long", strings.Repeat(strings.Repeat("f", 62)+".", 3) + strings.Repeat("g", 34), http.StatusBadRequest},
		{"undotted 64", strings.Repeat("h", 64), http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.NewReader(`{"name": "` + tt.bucket + `"}`)

			resp, err := ts.Client().Post(ts.URL+"/storage/v1/b?project=p1", "application/json", body)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("create %q: status=%d, want %d", tt.bucket, resp.StatusCode, tt.wantStatus)
			}

			if tt.wantStatus != http.StatusBadRequest {
				return
			}

			var out struct {
				Error struct {
					Errors []struct {
						Reason string `json:"reason"`
					} `json:"errors"`
				} `json:"error"`
			}

			if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
				t.Fatal(err)
			}

			if len(out.Error.Errors) == 0 || out.Error.Errors[0].Reason != "invalid" {
				t.Errorf("create %q: errors=%+v, want reason invalid", tt.bucket, out.Error.Errors)
			}
		})
	}
}
