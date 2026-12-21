# One 🐋

**Utilities for [One Big Text File-style](https://jeffhuang.com/productivity_text_file/) note taking**

- 🌿 All your notes live in a single, plain-text Markdown file
- 🍱 Automatic organization of daily and nested notes
- 🌍 Browse your notes with a minimal, keyboard-friendly web UI
- 🔖 Organize freely with `#tags`, `[[wiki links]]`, and emoji icons
- ✨ CLI tools to list, sort, lint, and format your notes file

## Installation

```sh
go install github.com/andreasphil/one@latest
```

Formatting notes requires [oxfmt](https://oxc.rs/docs/guide/usage/formatter) in your `PATH`.

## Usage

Here's an example of what a valid notes file looks like:

````md
# 01.08.2026

This heading starts a new note. Since its title matches the DD.MM.YYYY format,
it's recognized as a daily note.

## Standup 📋

Level 2 headings inside a daily note become their own child notes, so you can
group different things from the same day. The first emoji found in a note (like
the one above) is used as its icon.

Discussed the roadmap for #project-x, see [[Some other note]] for the details.
Wiki links point at the note with that title, including daily notes like
[[01.08.2026]] and child notes like [[Groceries]].

## Groceries

- Milk
- Eggs
- Coffee

# Some other note

Notes don't need a date at all. Add #tags anywhere in the text to make notes
easier to find later, and use fenced code blocks for anything that shouldn't
be parsed as markdown:

```sh
echo "this won't be touched by the parser"
```

Images, videos, and other files go into an attachments folder next to the
notes file: ![Whiteboard](./attachments/whiteboard.jpg)
````

Run `one web --input <file>` to browse a notes file like this one in the browser. To keep the web UI running in the background on macOS, use [`scripts/one-service`](./scripts/one-service). `one-service install` asks for your paths and sets up a launchd agent that starts at login and restarts on crashes. It also has `uninstall`, `restart`, `status`, and `logs`.

Run `one --help` to see everything else `one` can do, such as sorting, linting, and formatting notes from the command line.

## Development

Tools: [Go](https://go.dev) ∙ [pnpm](https://pnpm.io/) ∙ [mise](https://mise.jdx.dev)

```sh
mise run dev    # start the web server with hot reload
mise run fmt    # format Go code and templates
mise run test   # run tests
```

## Credits

- Open source packages listed in [go.mod](./go.mod)
- Icons by [Lucide](https://lucide.dev)
- Inspired by Jeff Huang's [My productivity app is a never-ending .txt file](https://jeffhuang.com/productivity_text_file/) and Andrej Karpathy's [The Append-and-Review Note](https://karpathy.bearblog.dev/the-append-and-review-note/)
- Web interface architecture loosely based on [How I write HTTP services in Go after 13 years](https://grafana.com/blog/how-i-write-http-services-in-go-after-13-years/) and [Simple Lists](https://benhoyt.com/writings/simple-lists/)

Thanks 🙏
