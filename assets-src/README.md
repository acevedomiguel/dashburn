# Image sources

Editable sources for the README screenshots and the images published under
`site/assets/images/`. Nothing in this directory is deployed; only the
generated outputs in `site/` ship.

All imagery comes from `dashburn demo`, which renders the synthetic fixtures in
`internal/provider/demo.go`. Every value is invented: no credential,
configuration, cache, or network access is involved. Never capture a real
account.

## Terminal demo

```sh
make build
vhs assets-src/terminal-demo.tape         # writes assets-src/terminal-demo.png
vhs assets-src/terminal-demo-narrow.tape  # writes assets-src/terminal-demo-narrow.png
node scripts/build-site-images.mjs        # writes site/assets/images/terminal-demo.{avif,webp}
```

The wide PNG is the README screenshot and the source for the deployed AVIF/WebP
pair; the narrow PNG shows the stacked layout in the README. VHS is a local-only
tool (`brew install vhs`); CI never regenerates images.

The amounts are fixed, so a recapture stays meaningful: `$42.10` remaining,
`$12.00` over thirty days, `75.0%` of the 5-hour quota. The dates and countdowns
follow the clock, so the table ends on the day of the capture.

## Social preview

```sh
node scripts/capture-social-preview.mjs  # writes site/assets/images/social-preview.png
```

Renders `assets-src/social-preview.html` with Playwright at 1200 x 630 and
commits the result. Edit the HTML to change the design.
