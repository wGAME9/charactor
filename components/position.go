package components

import "github.com/yohamta/donburi"

type position struct {
	X, Y float64
}

var Position = donburi.NewComponentType[position]()
