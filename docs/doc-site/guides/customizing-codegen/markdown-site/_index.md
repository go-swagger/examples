---
title: "API documentation site"
weight: 6
description: "Generate markdown pages for Hugo, then adapt them to a theme with your own templates"
---

`swagger generate markdown site` writes a folder of markdown pages from a spec: one
page per operation and one per model. Hugo builds them with any theme. This example
starts from these pages, then changes a few templates to use the shortcodes of the
[Relearn](https://mcshelby.github.io/hugo-theme-relearn/) theme. It is also a short
introduction to custom templates.

**[Browse the result](petstore/)**: the pages below this one are generated.

{{% callout tip %}}
Source: [`markdown-site/`](https://github.com/go-swagger/examples/tree/master/markdown-site).
See also the [usage page](https://goswagger.io/go-swagger/usage/generate_markdown_site/) of the command.
{{% /callout %}}

## 1. Generate the pages

```sh
swagger generate markdown site -f swagger.yml -t neutral --ensure-target
```

The pages hold plain markdown and front matter, so you can read
[the result](https://github.com/go-swagger/examples/tree/master/markdown-site/neutral)
on GitHub: the first page links to the others. To publish it, generate into the `content`
folder of a Hugo site.

## 2. Add a template

Put your templates in a directory of your own, with the same paths as the
[built-in ones](https://github.com/go-swagger/go-swagger/tree/master/generator/templates/markdown/site).
The path gives the name: `markdown/site/badge.gotmpl` is `markdownSiteBadge`.

go-swagger has no template with that name. Ours shows an HTTP method as a colored badge:

{{< code file="markdown-site/templates/markdown/site/badge.gotmpl" lang="go-html-template" >}}

The backquotes hold a Hugo shortcode, which Go templates would not parse otherwise.

## 3. Replace a template

`optable.gotmpl` exists in go-swagger: it renders the tables of operations. Our copy
moves the method to the first column, and calls the badge:

{{< code file="markdown-site/templates/markdown/site/optable.gotmpl" lang="go-html-template" >}}

`pageRef` finds the page of an operation or a model, from the page being rendered. See
the table in the [page of a tag](petstore/pet/).

## 4. Use more of the theme

`response.gotmpl` renders each response as a tab, with a color for its status code:

{{< code file="markdown-site/templates/markdown/site/response.gotmpl" lang="go-html-template" >}}

`operation.gotmpl` puts the tabs together. It also shows the authentication in a callout:

{{< code file="markdown-site/templates/markdown/site/operation.gotmpl" lang="go-html-template" >}}

See [the page of an operation](petstore/pet/pet-create/). The other templates, such as those
of the models, are still the built-in ones.

## 5. Change the folders

The `layout` section of a configuration file tells which template renders each page, and
where it goes. This one puts the folders of the tags at the top, and renames `models`
to `schemas`:

{{< code file="markdown-site/config.yml" lang="yaml" >}}

The links follow, because `pageRef` knows the new paths.

## 6. Generate again

```sh
swagger generate markdown site -f swagger.yml -t relearn --ensure-target \
  --template-dir templates --config-file config.yml
```

## Related

- [Custom templates](../custom-templates/) — the same mechanism, for generated code.
