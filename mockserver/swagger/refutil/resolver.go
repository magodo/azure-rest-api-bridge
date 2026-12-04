package refutil

import (
	"encoding/json"
	"fmt"

	"github.com/go-openapi/spec"
)

func resolveAny(ref spec.Ref, target any, cache *Cache) error {
	if !ref.HasFullFilePath {
		return fmt.Errorf("Only normalized reference is allowed")
	}

	doc, err := cache.loadDoc(ref.GetURL().Path)
	if err != nil {
		return err
	}

	res := doc
	if ref.String() != "" {
		res, _, err = ref.GetPointer().Get(doc)
		if err != nil {
			return err
		}
	}

	b, err := json.Marshal(res)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, target)
}

// ResolvePathItem resolves a path item pointed by a normalized reference.
func ResolvePathItem(ref spec.Ref, cache *Cache) (*spec.PathItem, error) {
	pi := new(spec.PathItem)
	if err := resolveAny(ref, pi, cache); err != nil {
		return nil, err
	}
	return pi, nil
}

// ResolveResponse resolves a response pointed by a normalized reference.
func ResolveResponse(ref spec.Ref, cache *Cache) (*spec.Response, error) {
	resp := new(spec.Response)
	if err := resolveAny(ref, resp, cache); err != nil {
		return nil, err
	}
	return resp, nil
}

// ResolveSchema resolves a schema pointed by a normalized reference.
func ResolveSchema(ref spec.Ref, cache *Cache) (*spec.Schema, error) {
	schema := new(spec.Schema)
	if err := resolveAny(ref, schema, cache); err != nil {
		return nil, err
	}
	return schema, nil
}

// RResolveResponse recursively resolve a response (pointed by ref) by following its refs until it is a concrete response (no ref anymore), or until an already visited reference is hit.
// The 2nd to last return value is used to indicate whether the resolving ends normally (true) or due to hit a cyclic ref (false).
// Only when it is normally ended, the final response, its pointing reference and all the visited references are returned.
// Note that the visited references only include explicitly defined reference during the reference following, which doesn't include the input ref, unless explicitly mark the input is ref via inputIsRef.
func RResolveResponse(ref spec.Ref, visitedRefs map[string]bool, inputIsRef bool, cache *Cache) (*spec.Response, spec.Ref, map[string]bool, bool, error) {
	visited := map[string]bool{}
	for k, v := range visitedRefs {
		visited[k] = v
	}

	if !ref.HasFullFilePath {
		return nil, spec.Ref{}, nil, false, fmt.Errorf("Only normalized reference is allowed")
	}

	if _, ok := visited[ref.String()]; ok {
		return nil, spec.Ref{}, nil, false, nil
	}
	if inputIsRef {
		visited[ref.String()] = true
	}

	for {
		resp, err := ResolveResponse(ref, cache)
		if err != nil {
			return nil, spec.Ref{}, nil, false, fmt.Errorf("resolving %s: %v", ref.String(), err)
		}

		if resp.Ref.String() == "" {
			return resp, ref, visited, true, nil
		}

		ref, err = NormalizeFileRef(resp.Ref, ref.GetURL().Path)
		if err != nil {
			return nil, spec.Ref{}, nil, false, err
		}

		if _, ok := visited[ref.String()]; ok {
			return nil, spec.Ref{}, nil, false, nil
		}
		visited[ref.String()] = true
	}
}

// RResolve recursively resolve a schema (pointed by ref) by following its refs until it is a concrete schema (no ref anymore), or until an already visited reference is hit.
// The 2nd to last return value is used to indicate whether the resolving ends normally (true) or due to hit a cyclic ref (false).
// Only when it is normally ended, the final schema, its pointing reference and all the visited references are returned.
// Note that the visited references only include explicitly defined reference during the reference following, which doesn't include the input ref, unless explicitly mark the input is ref via inputIsRef.
func RResolve(ref spec.Ref, visitedRefs map[string]bool, inputIsRef bool, cache *Cache) (*spec.Schema, spec.Ref, map[string]bool, bool, error) {
	visited := map[string]bool{}
	for k, v := range visitedRefs {
		visited[k] = v
	}

	if !ref.HasFullFilePath {
		return nil, spec.Ref{}, nil, false, fmt.Errorf("Only normalized reference is allowed")
	}

	if _, ok := visited[ref.String()]; ok {
		return nil, spec.Ref{}, nil, false, nil
	}
	if inputIsRef {
		visited[ref.String()] = true
	}

	for {
		schema, err := ResolveSchema(ref, cache)
		if err != nil {
			return nil, spec.Ref{}, nil, false, fmt.Errorf("resolving %s: %v", ref.String(), err)
		}

		if schema.Ref.String() == "" {
			return schema, ref, visited, true, nil
		}

		ref, err = NormalizeFileRef(schema.Ref, ref.GetURL().Path)
		if err != nil {
			return nil, spec.Ref{}, nil, false, err
		}

		if _, ok := visited[ref.String()]; ok {
			return nil, spec.Ref{}, nil, false, nil
		}
		visited[ref.String()] = true
	}
}
