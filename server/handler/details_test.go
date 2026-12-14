// Copyright 2026 Palantir Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package handler

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"goji.io"
	"goji.io/pat"
)

func TestParsePullParams(t *testing.T) {
	tests := []struct {
		name           string
		numberParam    string
		expectedNumber int
		expectedOK     bool
	}{
		{
			name:           "valid pull request number",
			numberParam:    "123",
			expectedNumber: 123,
			expectedOK:     true,
		},
		{
			name:           "minimum valid pull request number",
			numberParam:    "1",
			expectedNumber: 1,
			expectedOK:     true,
		},
		{
			name:           "max int32 pull request number",
			numberParam:    strconv.FormatInt(math.MaxInt32, 10),
			expectedNumber: math.MaxInt32,
			expectedOK:     true,
		},
		{
			name:        "zero pull request number",
			numberParam: "0",
			expectedOK:  false,
		},
		{
			name:        "negative pull request number",
			numberParam: "-1",
			expectedOK:  false,
		},
		{
			name:        "overflows int32 by one",
			numberParam: strconv.FormatInt(math.MaxInt32+1, 10),
			expectedOK:  false,
		},
		{
			name:        "overflows uint32 wraparound value",
			numberParam: strconv.FormatInt(1<<32+1, 10),
			expectedOK:  false,
		},
		{
			name:        "overflows int64",
			numberParam: "99999999999999999999",
			expectedOK:  false,
		},
		{
			name:        "non-numeric pull request number",
			numberParam: "abc",
			expectedOK:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotOwner, gotRepo string
			var gotNumber int
			var gotOK bool

			mux := goji.NewMux()
			mux.HandleFunc(pat.Get("/:owner/:repo/:number"), func(w http.ResponseWriter, r *http.Request) {
				gotOwner, gotRepo, gotNumber, gotOK = parsePullParams(r)
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/MaintainX/policy-bot/%s", tc.numberParam), nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "MaintainX", gotOwner)
			assert.Equal(t, "policy-bot", gotRepo)
			assert.Equal(t, tc.expectedOK, gotOK)
			assert.Equal(t, tc.expectedNumber, gotNumber)
		})
	}
}

func TestDetailsRejectsInvalidPullNumber(t *testing.T) {
	details := &Details{}
	mux := goji.NewMux()
	mux.HandleFunc(pat.Get("/:owner/:repo/:number"), func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, details.ServeHTTP(w, r))
	})

	for _, rawNumber := range []string{"0", "-5", "2147483648", "4294967297", "not-a-number"} {
		t.Run(rawNumber, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/MaintainX/policy-bot/"+rawNumber, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}
