package requirement

import "context"

type Requirement interface {
	Name() string
	Check(ctx context.Context) (result string, err error)
}
