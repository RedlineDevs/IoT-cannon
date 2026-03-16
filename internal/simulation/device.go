package simulation

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type PayloadGenerator interface {
	Generate(dev *Device) ([]byte, error)
}

type JSONPayloadGenerator struct{}

func (g *JSONPayloadGenerator) Generate(dev *Device) ([]byte, error) {
	return json.Marshal(dev)
}

type Device struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	
	rng *rand.Rand
}

func NewDevice(id int) *Device {
	source := rand.NewSource(time.Now().UnixNano() + int64(id))
	rng := rand.New(source)

	return &Device{
		ID:  fmt.Sprintf("dev-%d", id),
		X:   rng.Intn(1000),
		Y:   rng.Intn(1000),
		rng: rng,
	}
}

func (d *Device) Step() {
	d.X += d.rng.Intn(11) - 5
	d.Y += d.rng.Intn(11) - 5
}

func (d *Device) InitialJitter() {
	time.Sleep(time.Duration(d.rng.Intn(1000)) * time.Millisecond)
}
