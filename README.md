**GoRe** - **Go** projects **Re**construction into [C4-model](https://c4model.com)
---


## Parse project into model

Recursively parse entire directory that contains some Go project using go/packages.
Convert project's package tree into model of components and relations between them.
Features:
- ignore some packages, filtering them out by name.
- use package DocText as Component description.
- determine direction of relations based on import statements.

## Generate Structurizr DSL

Translate resulting model into Structurizr DSL - C4 Model language.