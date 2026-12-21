# AGENTS.md

This file provides guidance to automation tools and agents when working with code in this repository.

## Getting Started

### Prerequisites
- **Go** (v1.21 or later) - Required for Hugo modules
- **Hugo Extended** (v0.146 or later) - Required by the Hextra theme

### Common Commands

```bash
# Start development server
hugo server

# Start development server with drafts enabled
hugo server -D

# Start server accessible from other devices
hugo server --bind 0.0.0.0

# Build for production
hugo --gc --minify

# Build with production environment
HUGO_ENV=production hugo --gc --minify

# Update Hugo modules
hugo mod get -u

# Create new content page
hugo new <section>/<filename>.md
```

## Project Architecture

This is a Hugo static website with two distinct layout systems:

1. **Custom Bootstrap-based layouts** (project-owned) for the homepage, articles, and marketing pages
2. **The Hextra theme** for the `content/docs/` documentation section

The structure follows standard Hugo conventions:

### Content Structure
- `content/` - Markdown content files
  - `_index.md` - Homepage content
  - `about.md`, `charter.md`, `documentation.md`, `faq.md`, `get-started.md`, `research.md` - Main pages

### Templates
- `layouts/` - Custom Hugo templates
  - `_default/` - Base templates (overrides theme)
  - `partials/` - Reusable template snippets
  - `shortcodes/` - Custom shortcodes for content formatting

### Assets
- `assets/` - Source assets processed by Hugo
- `static/` - Static files served as-is

### Configuration
- `hugo.toml` - Hugo configuration file
- `go.mod` - Go module dependencies (for Hugo modules)

## Custom Shortcodes

The site includes several custom shortcodes for content formatting:

### Columns
```markdown
{{< columns cols="3" >}}
### Column 1
Content here.
<--->
### Column 2
Content here.
<--->
### Column 3
Content here.
{{< /columns >}}
```

### Cards
```markdown
{{< site-cards cols="2" >}}
{{< site-card title="Card Title" href="/link" >}}
Card description.
{{< /site-card >}}
{{< /site-cards >}}
```

### Tabs
```markdown
{{< site-tabs name="example" >}}
{{% site-tab name="tab1" title="First Tab" %}}
Tab content here.
{{% /site-tab %}}
{{% site-tab name="tab2" title="Second Tab" %}}
More content.
{{% /site-tab %}}
{{< /site-tabs >}}
```

Note: these shortcodes are prefixed `site-` so they do not shadow the same-named shortcodes provided by the Hextra theme on `/docs/` pages.

## Theme

The `/docs/` documentation section uses the [Hextra](https://imfing.github.io/hextra/) theme imported as a Hugo module. Docs pages resolve to `layouts/docs/baseof.html`, a vendored copy of Hextra's base template in which the `head.html`, `navbar.html` and `footer.html` partial calls are renamed to `layouts/partials/hextra/*.html` — this prevents them from colliding with the project's own partials of the same names, which the custom site layout relies on.

Everything outside `/docs/` is rendered by the project's own templates in `layouts/_default/` and `layouts/home.html`, styled by Bootstrap 5. The Bootstrap stylesheet is vendored pre-compiled at `assets/css/site.css` (originally produced by the former Lotus Docs theme's Sass pipeline; there is no Sass compilation in this project anymore) and Bootstrap JS is loaded from a CDN in `layouts/_default/baseof.html`.

When upgrading Hextra (`hugo mod get -u github.com/imfing/hextra`), re-compare `layouts/docs/baseof.html` and `layouts/partials/hextra/*` against the theme's `layouts/baseof.html` and `layouts/_partials/*.html`.

## Deployment

The site is built and deployed to the production web host via FTP by GitHub Actions when changes are pushed to the `main` branch. The build output is generated in the `public/` directory.
