package syncmongo

import (
	"fmt"
	"sync/atomic"
)

type IDGenerator struct {
	counter uint64
}

func (g *IDGenerator) NextID() uint64 {
	// Atomic increment ensures thread-safety and strict monotonicity
	return atomic.AddUint64(&g.counter, 1)
}

func main() {
	gen := &IDGenerator{}
	fmt.Println(gen.NextID()) // 1
	fmt.Println(gen.NextID()) // 2
}
