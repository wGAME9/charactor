package main

import "github.com/yohamta/donburi"

var world = donburi.NewWorld()

var Player = donburi.NewComponentType[player]()

var entity = world.Create(Player)

var entry = world.Entry(entity)
