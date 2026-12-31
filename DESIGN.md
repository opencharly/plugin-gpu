# DESIGN.md — plugin-gpu: the type `gpu`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `gpu`, which this repository serves. Its rules have ids of their own, `D-GPU-<n>`.

**D-GPU-1 The capability type `gpu` is a graphics card of the host that a node is given.** A node names it
under `need:`, and the deployment does not start on a host without the card, or under `use:`, and it starts
without it; a deployment is given no card unless something in it asks for one, and a lease names one
concrete card only. The vendors are `nvidia`, `amd` and `intel`, each with its settings or with none
(`amd: {}`); `gpu: {}` names no vendor, takes any card that the local document lists as leasable, and has no
settings. Under `need:`, an entry that names two vendors starts only on a host with a card of each.

**D-GPU-2 `memory` says how much memory of the card the deployment needs.** The start waits, up to a
deadline, until the card has that much free.

**D-GPU-3 Deployments share a card, unless the driver takes it away from the host, as passing it through to
a virtual machine does; with `exclusive: true`, one deployment has it alone while it runs.** A grant that
holds a host card has the lease mode the driver's mechanism gives, `shared` where it names none, and core
leases the resource at the stricter of the entry's mode and the mechanism's. On one card shared leases
coexist and an exclusive lease coexists with none: an exclusive entry is refused while another one has the
card, and every other one that needs the card is refused while it runs, the error naming every holder, and
charly never stops a holder for another deployment. The exception is a holder that says `preemptible: true`
in its `pod:` or `vm:`: instead of the refusal it is stopped for a deployment that does not say so, and by
default started again when that one ends.

**D-GPU-4 A card that is not in the mode the mechanism needs is refused with `unmet`.**

## Shapes

`schema/gpu.cue` holds `#GpuType` with its `key`, `need`, `use` and `lease`, `#GpuNeed` with `memory`, and
`_gpu`, the rows of the vendor words.
