package caravel

import "github.com/Shopify/go-lua"

type CaravelModule interface {
	Validate(*lua.State) int
	Run(*lua.State) int
}

type CaravelModuleResult interface {
	Valid() (bool, error)
}

type CaravelModuleParameters interface {
	Valid() (bool, error)
}

type CaravelResult struct {
	Changed    bool
	Failed     bool
	Error      error
	Parameters CaravelModuleParameters
	Module     CaravelModuleResult
}
