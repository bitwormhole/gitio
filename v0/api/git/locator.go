package git

import "github.com/bitwormhole/gitio/v0/api/paths"

type Locator interface {
	Locate(wd paths.Path) (*Layout, error)
}
