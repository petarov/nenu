<p align="left">
<img src="assets/nenu-mascot.png" alt="Cyborg-girl image" width="180"/>
</p>

nenu
===================

[![CI Build](https://github.com/petarov/nenu/actions/workflows/build.yml/badge.svg)](https://github.com/petarov/nenu/actions/workflows/build.yml)
[![Dependabot Updates](https://github.com/petarov/nenu/actions/workflows/dependabot/dependabot-updates/badge.svg)](https://github.com/petarov/nenu/actions/workflows/dependabot/dependabot-updates)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=petarov_nenu&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=petarov_nenu)

`пепи` - A tiny static site generator for your journal.

  * Single binary executable with no additional dependencies
  * Reads Jekyll-style markdown posts (see [Jekyll compatibility](#jekyll-compatibility))
  * Single YAML config file
  * Archive, Atom feed, and custom theme support

See the [demo](http://petarov.github.io/nenu/)

# Installation

[Download binaries](https://github.com/petarov/nenu/releases) for Linux (amd64, arm64), macOS (Apple Silicon) or Windows (amd64).

Every archive contains the binary, `config.yml.tpl`, `LICENSE` and the `themes` folder.

Create a new configuration file:

    cp ./config.yml.tpl config.yml

Make sure `title`, `url`, `timezone` and `font_link` are specified.

Set `timezone` to an IANA name such as `Europe/Sofia` or `UTC`, and avoid `GMT+N`.

The output folder is not cleaned before a build. Pages of deleted or unpublished posts stay until you remove them.

# Usage

Generate the website contents into an output folder called `_site` using the markdown files from `_posts`. By default, the website uses the `blazer` theme:

    nenu_linux_amd64 -p _posts -o _site

Specify another theme to use:

    nenu_linux_amd64 -p _posts -o _site -t themes/my-custom-theme

## Markdown post metadata

  * `title: <value>` - Post title
  * `subtitle: <value>` - Post subtitle. Optional.
  * `summary: <value>` - Post meta description. Optional.
  * `date: <RFC 3339>` - e.g. `2020-01-01T18:30:00+02:00`. Overrides the date shown on the post and in the feed. The post URL and ordering still use the file name date. Optional.
  * `publish: <true|false>` - Default `true`. Set to `false` to skip generating this post. Optional.

See examples in [test-data](test-data).

## Jekyll compatibility

Supported:
  * File names `YYYY-MM-DD-title.md` (also `.markdown`, `.mkd`, `.mdown`, `.mdwn`)
  * Front matter keys listed above; others (`layout`, `categories`, `tags`, ...) are ignored
  * `{{ site.url }}` and `{{ site.baseurl }}` in post bodies. `baseurl` is the path part
    of `site.url`, e.g. `/blog`, so write `{{ site.baseurl }}/images/x.jpg`.
  * `{{ "/images/x.jpg" | relative_url }}` and `{{ "/images/x.jpg" | absolute_url }}`
    on a quoted string. Variables as input or chained filters are not supported.

Not supported: any other Liquid tags or filters (`{% post_url %}`, `{% highlight %}`, ...). They are left as literal text.

# Development

пепи is a tool that should remain as small as possible. Adding new features is nice, but not really the goal of the project.

Refer to the [TODO](TODO.md) list to check what's ~~coming~~ missing.

Build the cross-platform binaries with `make build`.

If you'd like to add your own language locale, refer to `config/locales.go`.

# License

[MIT](LICENSE)
