package manufacture

import (
	"reflect"

	"github.com/janearc/slayer/manufacture/profilecheck"
	"gopkg.in/yaml.v3"
)

// profileNumbersPresent remains until the in-progress whale profile migration
// is integrated; other readers use the shared checker directly.
func profileNumbersPresent(file string, raw []byte, profileType reflect.Type, optional func(*yaml.Node, string) bool) error {
	return profilecheck.NumbersPresent(file, raw, profileType, optional)
}
