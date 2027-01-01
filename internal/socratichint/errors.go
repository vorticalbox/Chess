package socratichint

import "errors"

var (
	errNilPosition = errors.New("socratichint: nil position")
	errNilAnalysis = errors.New("socratichint: nil analysis engine")
	errNilLLM      = errors.New("socratichint: nil coach llm")
	errBadLevel    = errors.New("socratichint: level must be 1, 2, or 3")
)