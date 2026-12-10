package collectors

import "context"

type Collector interface {
	Name() string
	Collect(context.Context) (any, error)
}
