package schema

import "github.com/opencharly/spec/schema"

// #GpuType — the row of the capability type `gpu` (D-GPU-1). Core leases the card that a deployment is
// granted (D-GPU-3). An entry `gpu: {}` names no vendor and takes any card (D-GPU-1).
#GpuType: {
	key:   or(_gpuWord)
	need:  #GpuNeed
	use:   #GpuNeed
	lease: true
}

// #GpuNeed — what an entry states about the card: the `memory` the deployment needs on it (D-GPU-2).
#GpuNeed: {memory?: schema.#Size}

// _gpu — each vendor whose cards a deployment can be given.
_gpu:     {nvidia: {}, amd: {}, intel: {}} @vocab(gpu)
_gpuWord: [for word, _ in _gpu {word}]
