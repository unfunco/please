# please

Yet another YAML defined task runner.

## Getting started

### Example usage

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

## License

© 2021 [Daniel Morris](https://unfun.co)
