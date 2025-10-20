package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	lua "github.com/Shopify/go-lua"
	"github.com/lcrownover/goluaplay/internal/caravel"
	"github.com/lcrownover/goluaplay/internal/tbl"
)

// FileModuleParameters represents the parameters for the file module.
type FileModuleParameters struct {
	Path    string `lua:"path"`
	Content string `lua:"content"`
}

// Validate checks if the parameters are valid.
func (p FileModuleParameters) Valid() (bool, error) {
	if p.Path == "" {
		return false, errors.New("path is required")
	}
	return true, nil
}

// FileModuleResult represents the result of the file module.
type FileModuleResult struct {
	Created string
}

// Valid checks if the result is valid.
func (r FileModuleResult) Valid() (bool, error) {
	return true, nil
}

func FileModuleFunc(L *lua.State) int {
	res := caravel.CaravelResult{
		Changed:    false,
		Failed:     false,
		Error:      nil,
		Parameters: nil,
		Module:     nil,
	}
	// Parse inputs
	var p FileModuleParameters
	if L.TypeOf(1) != lua.TypeTable {
		res.Failed = true
		res.Error = errors.New("invalid parameter shape, pass a table dummy")
		return tbl.GenerateResult(L, res)
	}
	if v, ok := tbl.TableString(L, 1, "path"); ok {
		p.Path = v
	}
	if v, ok := tbl.TableString(L, 1, "content"); ok {
		p.Content = v
	}
	if ok, err := p.Valid(); !ok {
		res.Failed = true
		res.Error = fmt.Errorf("invalid parameters: %w", err)
		return tbl.GenerateResult(L, res)
	}
	res.Parameters = p

	res = process(res, p)

	fmt.Printf("result: %+v\n", res)

	return tbl.GenerateResult(L, res)
}

func process(r caravel.CaravelResult, p FileModuleParameters) caravel.CaravelResult {
	modres := FileModuleResult{Created: ""}
	r.Module = modres

	if dir := filepath.Dir(p.Path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			r.Failed = true
			r.Error = fmt.Errorf("failed to create directory %s: %w", dir, err)
			return r
		}
	}
	if current, err := os.ReadFile(p.Path); err == nil {
		if string(current) != p.Content {
			if err := os.WriteFile(p.Path, []byte(p.Content), 0o644); err != nil {
				r.Failed = true
				r.Error = fmt.Errorf("failed to write file %s: %w", p.Path, err)
				return r
			} else {
				r.Changed = true
				modres.Created = p.Path
				r.Module = modres
			}
		}
	} else {
		if err := os.WriteFile(p.Path, []byte(p.Content), 0o644); err != nil {
			r.Failed = true
			r.Error = fmt.Errorf("failed to write file %s: %w", p.Path, err)
			return r
		} else {
			r.Changed = true
			modres.Created = p.Path
			r.Module = modres
		}
	}
	return r
}
