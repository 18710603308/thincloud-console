// Package registry maps datasource kind keys to their constructors.
//
// Adding a datasource = implement driver.Driver in internal/driver/<kind>,
// then append its constructor here.
package registry

import (
	"fmt"
	"sort"

	"github.com/18710603308/thincloud-console/internal/config"
	"github.com/18710603308/thincloud-console/internal/driver"
	"github.com/18710603308/thincloud-console/internal/driver/mysql"
)

var registry = map[string]driver.Constructor{
	"mysql": mysql.New,
}

// Available returns sorted supported kind keys.
func Available() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Get instantiates and connects a driver by kind key.
func Get(kind string, p config.Profile) (driver.Driver, error) {
	ctor, ok := registry[kind]
	if !ok {
		return nil, fmt.Errorf("unsupported datasource kind: %q; available: %s", kind, Available())
	}
	return ctor(p)
}
