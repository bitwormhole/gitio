package v0

import "strconv"

const (
	theModuleName = "github.com/bitwormhole/gitio/v0"
	theModuleVer  = "v0.0.0"
	theModuleRev  = 0
)

////////////////////////////////////////////////////////////////////////////////

func About() map[string]string {

	info := make(map[string]string)
	rev := strconv.Itoa(theModuleRev)

	info["name"] = theModuleName
	info["version"] = theModuleVer
	info["revision"] = rev

	return info
}

////////////////////////////////////////////////////////////////////////////////
