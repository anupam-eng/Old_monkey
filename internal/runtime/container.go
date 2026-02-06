// Package runtime 
//  uber  dig 
package runtime

import (
	"go.uber.org/dig"
)

// container 
// 
var container *dig.Container

// init 
// 
func init() {
	container = dig.New()
}

// GetContainer 
// 
func GetContainer() *dig.Container {
	return container
}
