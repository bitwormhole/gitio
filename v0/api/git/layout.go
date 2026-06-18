package git

import "github.com/bitwormhole/gitio/v0/api/paths"

type Layout struct {
	WD paths.Path // the Working-Directory

	DotGit paths.Path // the '.git' location (file|dir)

	Objects paths.Path // the '{repo}/objects' dir

	Refs paths.Path // the '{repo}/refs' dir

}
