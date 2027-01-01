# NewsFeed

Custom news feed, displayed on GitHub Pages (only public for GitHub Pages). It collects the RSS and Atom
feeds listed in `sources.yaml` and shows the last 14 days on one web page.

## Intended usage

This project is built around the sources I want
to read, and **contributions are not accepted**. Issues and pull requests,
including suggestions for new sources, are therefore disabled.

## Add a source

Add an entry to `sources.yaml`:

```yaml
sources:
  - name: Go blog
    url: https://go.dev/blog/feed.atom
    category: Languages
```

| Field      | Required | Meaning                                       |
| ---------- | -------- | --------------------------------------------- |
| `name`     | yes      | Shown below each entry                        |
| `url`      | yes      | Full `http` or `https` address of the feed    |
| `category` | no       | Shown next to the name                        |

Then run `make run` and check the result in `public/index.html`.

Good to know:

- The URL must point to the feed itself, not to the website.
- If several sources contain the same link, the one listed first is shown.
- Entries without a date or a full link are skipped.
- The page is public, so do not add feeds with a password or token in the URL.

## Run locally

    make run            # writes public/index.html
    make test
    make lint           # needs golangci-lint v2
    make build          # writes bin/newsfeed

## Publish

The "Publish" workflow builds the page and publishes it to GitHub Pages. It runs
once a day and on every push to `main`, and can also be started from the Actions
tab.

GitHub Pages must be enabled once: in the repository settings, under Pages, set
Source to "GitHub Actions".
