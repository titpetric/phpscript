| Example | What it does |
|---|---|
| `phpscript use code app` | Records `app` as a local code root in `phpscript.sum`, then maps its classes into `ext/`; the tree stays in place. |
| `phpscript use code vendor/titpetric/minitpl/code` | Maps the classes under a vendored tree the project keeps in place. |
| `phpscript use code ./src` | Cleans the path, records it, and regenerates the class map over every root. |
