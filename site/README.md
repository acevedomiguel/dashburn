# DashBurn project website

Static site published to GitHub Pages at
<https://acevedomiguel.github.io/dashburn/> by
`.github/workflows/pages.yml`. Plain HTML/CSS with optional vanilla
JavaScript — no build step, framework, or third-party resources. It shares its
structure and tooling with the sibling project sites.

## Local preview

```sh
node tests/site/serve.mjs 8321
```

Open <http://localhost:8321/dashburn/>. The helper server mounts the site at the
production base path `/dashburn/` and serves `404.html` for missing paths, like
GitHub Pages. Run `node tests/site/check-links.mjs` to validate links before
merging, and `npm run test:site` for the browser checks.

## Design system

The visual system follows `DESIGN.md` at the repository root, a copy of the
VoltAgent DESIGN.md from
[voltagent/awesome-design-md](https://github.com/voltagent/awesome-design-md).
It stays outside `site/`, so GitHub Pages does not publish it.

- Canvas `#101010`, hairline `#3d3a39`, ink `#f2f2f2`, body `#bdbdbd`.
- One accent, electric green `#00d992`, for primary CTAs and the hero eyebrow.
- Inter with system fallbacks for text; SF Mono and its fallbacks for code.
- 6px button radius, 8px card radius, 1px hairline cards, no card shadows.

## Conventions

- Follow `DESIGN.md` for visual changes, and keep the tokens in
  `assets/css/site.css`.
- Keep everything self-hosted: no external fonts, scripts, images, or embeds.
- Keep scripts and styles in external files so the Content Security Policy in
  each page's `<head>` needs no `'unsafe-inline'`.
- All imagery must use synthetic data (see `assets-src/README.md`). Never commit
  real account responses, tokens, or identifiers.
- `404.html` uses absolute `/dashburn/`-prefixed asset links because GitHub
  Pages serves it for missing paths at any depth; the homepage uses relative
  links.
