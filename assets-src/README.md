# Image sources

Editable sources for the README screenshot and the images published under
`site/assets/images/`. Nothing in this directory is deployed; only the
generated outputs in `site/` ship.

All imagery uses the sanitized fixtures in `internal/ui/fixture_test.go`
(`syntheticKimi`, `syntheticOpenRouter`). Never capture a real account.

## Terminal demo

The frame is rendered through `ui.Render` with the fake providers, so every
value is invented: `$42.10` remaining, `$12.00` over 30 days, `75.0%` of the
5-hour quota. No token, configuration, cache, or network access is involved.

Current procedure:

1. Render the frame from the fixtures with a throwaway Go test in
   `internal/app` that calls `ui.Render` at 118x40 (wide) and 64x60 (narrow),
   writing the plain frames to files.
2. Convert the ANSI frames to PNG.
3. Delete the throwaway test; only the PNGs are committed.
4. `node scripts/build-site-images.mjs` writes the deployed AVIF/WebP pair.

> DashBurn does not yet have a `dashburn demo` command, so step 1 needs a
> throwaway harness. Kimiburn and RouteBurn render theirs with
> `kimiburn demo` and `routeburn demo`. Adding the same command here is
> tracked as a follow-up; the capture then becomes
> `vhs assets-src/terminal-demo.tape` like the siblings.

## Social preview

```sh
node scripts/capture-social-preview.mjs  # writes site/assets/images/social-preview.png
```

Renders `assets-src/social-preview.html` with Playwright at 1200 x 630 and
commits the result. Edit the HTML to change the design.
