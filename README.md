# please

## Getting started

### Installation and usage

```bash
```

The following config snippet defines a single task using a verb and a noun,
the task specifies a single step that prints "Hello, world!" to the console
when executed.

```yaml
tasks:
  beep:
    steps:
    - exec: echo -ne '\007'

  say:
    hello:
      steps:
      - exec: echo "Hello, world!"
```

```bash
please say hello
```

#### Requirements

- A [Linux] or [macOS] operating system

```bash
```

### Development and testing

#### Requirements

- [Go] 1.20+

Clone the repository and change into the `please` directory.

```bash
git clone git@github.com:unfunco/please.git
cd please
```

## License

Copyright © 2023 [Daniel Morris]\
Made available under the terms of the [Apache License 2.0](LICENSE.md).

[daniel morris]: https://unfun.co
[linux]: https://www.linux.org
[macos]: https://www.apple.com/macos
[go]: https://golang.org
