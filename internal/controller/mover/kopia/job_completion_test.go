//go:build !disable_kopia

/*
Copyright 2026 The VolSync authors.

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published
by the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package kopia

import (
	"context"
	"testing"

	batchv1 "k8s.io/api/batch/v1"
)

// A job that succeeded after one or more failed attempts (Status.Failed > 0)
// must be treated as completed. Reporting it as still in progress left the
// ReplicationSource stuck in SyncInProgress forever: the job was never cleaned
// up and no further sync was scheduled.
func TestHandleJobCompletionForSource(t *testing.T) {
	tests := []struct {
		name      string
		succeeded int32
		failed    int32
		completed bool
	}{
		{"first-try success", 1, 0, true},
		{"success after failed attempts", 1, 3, true},
		{"still running", 0, 0, false},
		{"retrying after failed attempts", 0, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Mover{isSource: true}
			job := &batchv1.Job{Status: batchv1.JobStatus{Succeeded: tt.succeeded, Failed: tt.failed}}

			result, err := m.handleJobCompletion(context.Background(), job, nil)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Completed != tt.completed {
				t.Fatalf("expected Completed=%v for Succeeded=%d Failed=%d, got %v",
					tt.completed, tt.succeeded, tt.failed, result.Completed)
			}
		})
	}
}
