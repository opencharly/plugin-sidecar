# plugin-sidecar

The `sidecar` plugin kind for OpenCharly — decode of the authored `sidecar:`
entity.

`plugin-sidecar` serves the `sidecar` kind over the one Charly method table:
`NewServer()` answers `describe` and the `resolve` row, decoding the authored
`sidecar:` entity into `spec.Sidecar` (or a host de-type request into
`spec.SidecarResolveReply`) and returning `#ResolveOutput{value, digest}`. It
serves itself in **both** placements (compiled-in or out-of-process).

## What it provides

| Capability | Surface |
|---|---|
| `kind:sidecar` | decode of the authored `sidecar:` entity (the `sidecar:` kind) |

## How to use it

Compose the plugin candy in a box's `require:` list where a box or deploy authors a `sidecar:` node:

```yaml
- '@github.com/opencharly/plugin-sidecar/candy/plugin-sidecar:<tag>'
```

## Layout

- `candy/plugin-sidecar/` — the plugin module: `plugin.go` (`NewServer()` answering
  `describe` and the `resolve` row, `NewMeta()`, `CLIMain`), `resolve.go` (the
  sidecar de-type), `schema/sidecar.cue`, `params/cue_types_gen.go`,
  `cmd/serve/main.go`.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-automation:sidecar` — the sidecar-container model and
  pod networking this kind decodes. This candy carries no `skill:` entity of its
  own; the gap is tracked in
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- `/charly-internals:plugin` — the plugin/provider model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
