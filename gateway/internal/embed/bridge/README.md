# Bridge Files

This directory contains the Node.js SDK Bridge files that are embedded into the Go gateway binary.

## Build Process

During development, the bridge files are copied here from the `sdk-bridge` project:

1. Build the TypeScript bridge:
   ```bash
   cd sdk-bridge
   npm run build
   ```

2. Copy the output to this directory:
   ```bash
   cp -r dist/* ../gateway/internal/embed/bridge/
   ```

3. Ensure node_modules are available:
   ```bash
   cp -r node_modules/* ../gateway/internal/embed/bridge/node_modules/
   ```

For release builds, this is automated by the build pipeline.

## Files

- `index.js` - The compiled bridge entry point
- `*.js` - Compiled TypeScript modules
- `node_modules/` - Runtime dependencies

## Embedding

The Go embed directive in `embed.go` embeds all files in this directory into the gateway binary.
