package caravel

// CaravelModuleParameters represents the parameters for a Caravel module
type CaravelModuleParameters interface {
	Valid() (bool, error)
}

// CaravelModuleResult represents the result of a Caravel module execution
type CaravelModuleResult interface {
	Valid() (bool, error)
}

// CaravelResult represents the result of an entire Caravel application execution
type CaravelResult struct {
	Changed    bool
	Failed     bool
	Error      error
	Parameters CaravelModuleParameters
	Module     CaravelModuleResult
}
