# plugin-gpu

The capability type `gpu`: a graphics card of the host that a node is given.

## What it provides

- `type:gpu` — an entry of `need:` or `use:` that asks for a card of one vendor, or for any. A deployment is given no
  card unless something in it asks for one.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  gpu: '@github.com/opencharly/plugin-gpu:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-gpu/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names the card it is given:

```yaml
trainer:
  description: Trains a model on an NVIDIA card that it has alone.
  need:
    gpu:
      nvidia: {exclusive: true}

encoder:
  description: Encodes video on any graphics card, and on the processor without one.
  use:
    gpu: {}
```

- The vendors are `nvidia`, `amd` and `intel`, each with its settings, or with none: `amd: {}`. `gpu: {}` names no
  vendor, takes any card and has no settings. Under `need:`, an entry that names two vendors starts only on a host
  with a card of each.
- Under `need:`, the deployment does not start on a host without the card. Under `use:`, it starts without it.
- `memory` says how much memory of the card the deployment needs. The start waits for that much to be free, up to a
  deadline.
- Deployments share a card, unless the driver takes it away from the host, as passing it through to a virtual machine
  does. With `exclusive: true`, one deployment has it alone while it runs: it is refused while another one has the card,
  and every other one that needs the card is refused while it runs. The message names the holder.
- The exception is a holder that says `preemptible: true` in its `pod:` or `vm:`. Instead of the refusal, it is stopped
  for a deployment that does not say so, and by default started again when that one ends.

A single hardware interface, such as `render` for drawing, is the type `device`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-gpu/plugin-gpu/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
