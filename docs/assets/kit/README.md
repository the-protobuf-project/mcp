# Diagram kit

`diagram.ts` draws; `render.ts` writes each `../<name>.svg` from its
`../<name>.diagram.ts`. Change a diagram by editing its source, then:

```console
$ node docs/assets/kit/render.ts docs/assets
```

CI runs it with `--check`. Node 22.18 or newer runs TypeScript directly.
These two files are copied from The Protobuf Project's kit; do not edit them
here.
