The editor should never import "Bubble Tea."

In other words, the Editor Engine must be completely independent.

Similarly, the Workspace should have no knowledge of colors, terminal rendering, or the UI.

This independence allows the Editor Engine to be used in other projects as well.

### Architecture
- Modular Monolith
- Hexagonal Architecture
- The Elm Architecture (UI)