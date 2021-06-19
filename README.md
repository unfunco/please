# please

Yet another YAML defined task runner.

Most of my projects include a Makefile, but I don't think I use Make correctly.
My Makefiles are usually all `.PHONY` targets, little-more than a way to
conveniently run some shell commands sequentially.

## Getting started

TODO

### Installation

TODO

### Example usage

TODO

```yaml
tasks:
  quote:
    björk:
      steps:
      - exec: echo "I'm no fucking Buddhist, but this is enlightenment."
```

```bash
please quote björk
```

TODO

## License

Copyright © 2021 [Daniel Morris]    
Source code made available under the terms of the [Apache License 2.0].

[Apache License 2.0]: LICENSE.md
[Daniel Morris]: https://unfun.co
