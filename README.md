# blogctl
Static markdown blog backend as a binary. Generated [my blog](https://evilcookie.de).

## Getting started

- create new folder for the blog environment: `mkdir blog`
- initialize blog: `blogctl init --path ./blog`
- create a new post:
  - interactively with `$EDITOR`: `bloctl post add -i --title="My first blog post"`
  - one-shot: `bloctl post add --path blog --title="My first blog post"`
- render html: `blogctl render --path blog -f`
- find your ready-to-serve blog in `./out`

## Post attachments

Place a file next to the post's Markdown and write `ATTACHMENT(coverage-report.html)`
in the body to create a download link. Code examples and Markdown links are left
alone. Rendering a public post copies the referenced
file with the post slug as a prefix. Use a plain filename without subdirectories,
starting with a letter, digit or underscore, followed by letters, digits, underscores,
dots or hyphens.
