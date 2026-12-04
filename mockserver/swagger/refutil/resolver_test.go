package refutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/go-openapi/spec"
	"github.com/stretchr/testify/require"
)

func TestRResolve(t *testing.T) {
	pwd, err := os.Getwd()
	require.NoError(t, err)

	specpathA := filepath.Join(pwd, "testdata", "a.json")
	specpathB := filepath.Join(pwd, "testdata", "b", "b.json")

	cases := []struct {
		name       string
		ref        string
		visited    map[string]bool
		inputIsRef bool
		outDesc    string
		outVisited map[string]bool
		outOwnRef  string
		outOK      bool
		err        bool
	}{
		{
			name:       "#/definitions/ConcreteModel",
			ref:        specpathA + "#/definitions/ConcreteModel",
			visited:    nil,
			outDesc:    "ConcreteModel",
			outVisited: map[string]bool{},
			outOwnRef:  specpathA + "#/definitions/ConcreteModel",
			outOK:      true,
		},
		{
			name:       "#/definitions/ConcreteModel (input is ref)",
			ref:        specpathA + "#/definitions/ConcreteModel",
			visited:    nil,
			inputIsRef: true,
			outDesc:    "ConcreteModel",
			outVisited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOwnRef: specpathA + "#/definitions/ConcreteModel",
			outOK:     true,
		},
		{
			name: "#/definitions/ConcreteModel (visited)",
			ref:  specpathA + "#/definitions/ConcreteModel",
			visited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOK: false,
		},
		{
			name:    "#/definitions/Model1",
			ref:     specpathA + "#/definitions/Model1",
			visited: nil,
			outDesc: "ConcreteModel",
			outVisited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOwnRef: specpathA + "#/definitions/ConcreteModel",
			outOK:     true,
		},
		{
			name: "#/definitions/Model1 (visited)",
			ref:  specpathA + "#/definitions/Model1",
			visited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOK: false,
		},
		{
			name:    "#/definitions/Model2",
			ref:     specpathA + "#/definitions/Model2",
			visited: nil,
			outDesc: "ConcreteModel",
			outVisited: map[string]bool{
				specpathA + "#/definitions/Model1":        true,
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOwnRef: specpathA + "#/definitions/ConcreteModel",
			outOK:     true,
		},
		{
			name:    "#/definitions/Circle1",
			ref:     specpathA + "#/definitions/Circle1",
			visited: nil,
			outOK:   false,
		},
		{
			name:    "#/definitions/Circle2",
			ref:     specpathA + "#/definitions/Circle2",
			visited: nil,
			outOK:   false,
		},
		{
			name:    "#/definitions/FromB",
			ref:     specpathA + "#/definitions/FromB",
			visited: nil,
			outDesc: "ConcreteModel",
			outVisited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
				specpathB + "#/definitions/FromA":         true,
			},
			outOwnRef: specpathA + "#/definitions/ConcreteModel",
			outOK:     true,
		},
		{
			name:    specpathB + "#/definitions/FromA",
			ref:     specpathB + "#/definitions/FromA",
			visited: nil,
			outDesc: "ConcreteModel",
			outVisited: map[string]bool{
				specpathA + "#/definitions/ConcreteModel": true,
			},
			outOwnRef: specpathA + "#/definitions/ConcreteModel",
			outOK:     true,
		},
		{
			name: "b/b.json#/definitions/FromA",
			ref:  "b/b.json#/definitions/FromA",
			err:  true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			schema, ownRef, visited, ok, err := RResolve(spec.MustCreateRef(tt.ref), tt.visited, tt.inputIsRef, nil)
			if tt.err {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.outVisited, visited)
			require.Equal(t, tt.outOK, ok)
			if schema == nil {
				require.Equal(t, tt.outDesc, "")
			} else {
				require.Equal(t, tt.outDesc, schema.Description)
			}
			require.Equal(t, tt.outOwnRef, ownRef.String())
		})
	}
}

func TestRResolveResponse(t *testing.T) {
	pwd, err := os.Getwd()
	require.NoError(t, err)

	specpathA := filepath.Join(pwd, "testdata", "a.json")
	specpathB := filepath.Join(pwd, "testdata", "b", "b.json")

	cases := []struct {
		name       string
		ref        string
		visited    map[string]bool
		outDesc    string
		outVisited map[string]bool
		outOwnRef  string
		outOK      bool
	}{
		{
			name:    "#/paths/p1/get/responses/200",
			ref:     specpathA + "#/paths/p1/get/responses/200",
			visited: nil,
			outDesc: "Concrete",
			outVisited: map[string]bool{
				specpathA + "#/responses/Concrete": true,
				specpathA + "#/responses/FromB":    true,
				specpathB + "#/responses/FromA":    true,
			},
			outOwnRef: specpathA + "#/responses/Concrete",
			outOK:     true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			schema, ownRef, visited, ok, err := RResolveResponse(spec.MustCreateRef(tt.ref), tt.visited, false, nil)
			require.NoError(t, err)
			require.Equal(t, tt.outVisited, visited)
			require.Equal(t, tt.outOK, ok)
			if schema == nil {
				require.Equal(t, tt.outDesc, "")
			} else {
				require.Equal(t, tt.outDesc, schema.Description)
			}
			require.Equal(t, tt.outOwnRef, ownRef.String())
		})
	}
}

func TestResolvePathItem(t *testing.T) {
	pwd, err := os.Getwd()
	require.NoError(t, err)

	specpathA := filepath.Join(pwd, "testdata", "a.json")

	pi, err := ResolvePathItem(spec.MustCreateRef(specpathA+"#/paths/p1"), nil)
	require.NoError(t, err)
	require.NotNil(t, pi)
	require.NotNil(t, pi.Get)
	require.NotNil(t, pi.Get.Responses)
	_, ok := pi.Get.Responses.StatusCodeResponses[200]
	require.True(t, ok)

	_, err = ResolvePathItem(spec.MustCreateRef("testdata/a.json#/paths/p1"), nil)
	require.Error(t, err)
}

func TestResolveCache(t *testing.T) {
	pwd, err := os.Getwd()
	require.NoError(t, err)

	specpathA := filepath.Join(pwd, "testdata", "a.json")
	specpathB := filepath.Join(pwd, "testdata", "b", "b.json")

	origLoader := spec.PathLoader
	t.Cleanup(func() {
		spec.PathLoader = origLoader
	})

	var mu sync.Mutex
	loads := map[string]int{}
	spec.PathLoader = func(pth string) (json.RawMessage, error) {
		mu.Lock()
		loads[pth]++
		mu.Unlock()
		return origLoader(pth)
	}

	// Nil cache disables caching: Model2 -> Model1 -> ConcreteModel loads a.json 3 times.
	sch, _, _, ok, err := RResolve(spec.MustCreateRef(specpathA+"#/definitions/Model2"), nil, false, nil)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "ConcreteModel", sch.Description)
	require.Equal(t, 3, loads[specpathA])

	// Non-nil cache: each file should only be loaded once across multiple resolutions.
	loads = map[string]int{}
	cache := NewCache()

	sch1, _, _, ok, err := RResolve(spec.MustCreateRef(specpathA+"#/definitions/Model2"), nil, false, cache)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "ConcreteModel", sch1.Description)
	require.Equal(t, 1, loads[specpathA])

	// Mutating the returned schema must not affect cached resolutions.
	sch1.Description = "Mutated"
	sch2, _, _, ok, err := RResolve(spec.MustCreateRef(specpathA+"#/definitions/ConcreteModel"), nil, false, cache)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "ConcreteModel", sch2.Description)
	require.Equal(t, 1, loads[specpathA])

	// Cross-file ref: a.json -> b.json -> a.json only loads b.json once and reuses cached a.json.
	sch3, _, _, ok, err := RResolve(spec.MustCreateRef(specpathA+"#/definitions/FromB"), nil, false, cache)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "ConcreteModel", sch3.Description)
	require.Equal(t, 1, loads[specpathA])
	require.Equal(t, 1, loads[specpathB])

	// Response and PathItem resolution reuse the same cached documents.
	resp, _, _, ok, err := RResolveResponse(spec.MustCreateRef(specpathA+"#/paths/p1/get/responses/200"), nil, false, cache)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, "Concrete", resp.Description)

	pi, err := ResolvePathItem(spec.MustCreateRef(specpathA+"#/paths/p1"), cache)
	require.NoError(t, err)
	require.NotNil(t, pi.Get)
	require.Equal(t, 1, loads[specpathA])
	require.Equal(t, 1, loads[specpathB])

	// Clear drops cached entries so next access reloads once.
	cache.Clear()
	_, _, _, ok, err = RResolve(spec.MustCreateRef(specpathA+"#/definitions/Model2"), nil, false, cache)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 2, loads[specpathA])
}

func TestResolveCacheConcurrent(t *testing.T) {
	pwd, err := os.Getwd()
	require.NoError(t, err)

	specpathA := filepath.Join(pwd, "testdata", "a.json")
	cache := NewCache()

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sch, _, _, ok, err := RResolve(spec.MustCreateRef(specpathA+"#/definitions/FromB"), nil, false, cache)
			require.NoError(t, err)
			require.True(t, ok)
			require.Equal(t, "ConcreteModel", sch.Description)

			resp, _, _, ok, err := RResolveResponse(spec.MustCreateRef(specpathA+"#/paths/p1/get/responses/200"), nil, false, cache)
			require.NoError(t, err)
			require.True(t, ok)
			require.Equal(t, "Concrete", resp.Description)

			pi, err := ResolvePathItem(spec.MustCreateRef(specpathA+"#/paths/p1"), cache)
			require.NoError(t, err)
			require.NotNil(t, pi.Get)
		}()
	}
	wg.Wait()
}
