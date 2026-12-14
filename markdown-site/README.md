# markdown-site

Generates a documentation site from a spec with `swagger generate markdown site`, first with the built-in templates,
then with custom ones for the [Relearn](https://mcshelby.github.io/hugo-theme-relearn/) theme of Hugo.

The [guide](https://goswagger.io/examples/guides/customizing-codegen/markdown-site/) explains each step and shows the result.

| Path | Content |
|---|---|
| `swagger.yml` | the spec |
| [`neutral/`](neutral/_index.md) | generated with the built-in templates |
| `templates/` | our templates: one is new, the others replace built-in ones |
| `config.yml` | our layout: folders and file names |
| `relearn/` | generated with our templates and layout |

```sh
swagger generate markdown site -f swagger.yml -t neutral --ensure-target

swagger generate markdown site -f swagger.yml -t relearn --ensure-target \
  --template-dir templates --config-file config.yml
```

GitHub displays the ids of some headings, such as `{#petcreate-201}`. Hugo reads them. For pages meant for GitHub, add
`--markdown-anchors github`.
