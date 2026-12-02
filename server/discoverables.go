package main

// Kind is a category of discoverable.
type Kind string

const (
	PlantSample Kind = "plant"
	TechDebris  Kind = "tech"
)

// Discoverable is a kind of item players find in rooms and collect.
type Discoverable struct {
	Name string
	Kind Kind
}

// discoverables lists every discoverable, in the order players see them.
var discoverables = []Discoverable{
	{"Xenocress", PlantSample},
	{"Alfalfa", PlantSample},
	{"Blackberry", PlantSample},
	{"Clover", PlantSample},
	{"Dandelion", PlantSample},
	{"Goatnip", PlantSample},
	{"Military Harvester", TechDebris},
	{"Small Drone", TechDebris},
	{"Flamethrower", TechDebris},
	{"Gas Mask", TechDebris},
	{"Weed Eater", TechDebris},
	{"Laser Sickle", TechDebris},
}

// discoverableCopies is how many of each discoverable world generation places.
const discoverableCopies = 5

func isDiscoverable(name string) bool {
	for _, d := range discoverables {
		if d.Name == name {
			return true
		}
	}
	return false
}
