// UNIT tests: exercise the Service in isolation — no HTTP, no network. These are
// the fast tests you run constantly. Style: TABLE-DRIVEN, the Go idiom — one test
// function loops over a slice of cases via t.Run subtests.
//
// Run:  go test ./06-testing/go            (all tests)
//       go test -run TestService ./06-testing/go
package vmapi

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestService_Create(t *testing.T) {
	cases := []struct {
		name    string
		in      CreateVMInput
		wantErr error // nil means "expect success"
	}{
		{"valid", CreateVMInput{Name: "web", VCPUs: 2}, nil},
		{"empty name", CreateVMInput{Name: "", VCPUs: 2}, ErrInvalidName},
		{"blank name", CreateVMInput{Name: "   ", VCPUs: 2}, ErrInvalidName},
		{"zero vcpus", CreateVMInput{Name: "web", VCPUs: 0}, ErrInvalidVCPUs},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewService() // fresh state per case -> tests stay independent
			vm, err := s.Create(tc.in)

			if tc.wantErr != nil {
				// require stops the test immediately on failure (use assert to keep going).
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, vm.ID)
			require.Equal(t, tc.in.Name, vm.Name)
			require.Equal(t, tc.in.VCPUs, vm.VCPUs)
		})
	}
}

func TestService_Get(t *testing.T) {
	s := NewService()

	_, ok := s.Get("missing")
	require.False(t, ok)

	vm, ok := s.Get("vm-1") // seeded in NewService
	require.True(t, ok)
	require.Equal(t, "web", vm.Name)
}
