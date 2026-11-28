package components

import "github.com/yohamta/donburi"

type velocity struct {
	X, Y float64
}

var Velocity = donburi.NewComponentType[velocity]()
