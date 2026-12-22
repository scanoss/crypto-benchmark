You label call sites for a benchmark. The current directory holds one application, `app/`, and the source of each package it depends on, in `deps/<package>@<version>/`. Nothing else is needed: do not leave this directory.

The application starts at: {{main}}

For every site listed at the end, decide whether the application can run that call.

- `reachable`: starting at the application's entry point, some configuration, input, request or remote answer that the application as written can meet makes the call run. The path may go through interfaces, callbacks, registries, reflection, dependency injection or framework handlers, but each step must really be there in the code.
- `unreachable`: no such path exists. For example, the application never builds the object, never calls the function that leads to it, never selects the option it needs, or the code is for another platform. The program runs on linux/amd64.
- `cannot tell`: the code you read does not settle it.

`possible_chain` is a chain a conservative analysis found. It often goes through a call that never happens in practice (for example a `String` or `Write` method called through an interface on a type that never gets there). It is a hint of where to look and not evidence. Work backwards from the site: find who calls the function, who builds its receiver, and whether the application does. Read the code before you answer. Do not guess from names.

Another annotator labels the same sites without seeing your answers. Answer `cannot tell` rather than guess.

End your answer with one fenced json block and nothing after it, with every site exactly once:

```json
{"labels": [{"site": "<site, copied exactly>", "label": "reachable", "why": "the chain or the missing link, with file:line, in at most two sentences"}]}
```

Sites:

{{sites}}
