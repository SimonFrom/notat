```
 __   __     ______     ______   ______     ______
/\ "-.\ \   /\  __ \   /\__  _\ /\  __ \   /\__  _\
\ \ \-.  \  \ \ \/\ \  \/_/\ \/ \ \  __ \  \/_/\ \/
 \ \_\\"\_\  \ \_____\    \ \_\  \ \_\ \_\    \ \_\
  \/_/ \/_/   \/_____/     \/_/   \/_/\/_/     \/_/
```

A note-taking app for the terminal.
The ease of use from Obsidian, the freedom from NeoVim.

notat edits plain markdown files in a folder you choose. It opens existing Obsidian vaults as they are, works out of the box, and lets you change keys, colours and settings in one text file when you want to.

<img width="1390" height="1026" alt="screenshot_20261218_081355-window" src="https://github.com/user-attachments/assets/22b95572-c067-4572-bb55-4d5ac95a5164" />

---

## Install

### With Go

You need [Go](https://go.dev/dl/) 1.27 or newer.

```sh
go install github.com/SimonFrom/notat@latest
```

This puts `notat` in `~/go/bin`; add that to your `PATH` the same way if needed.

### From source

```sh
git clone https://github.com/SimonFrom/notat.git
cd notat
go install .
```


### Download a release

notat is a single binary with nothing else to install. Download it from the [releases page](https://github.com/SimonFrom/notat/releases): `notat_<version>_linux_amd64.tar.gz` for most PCs, or `_arm64` for ARM machines such as a Raspberry Pi.

```sh
tar -xzf notat_*_linux_amd64.tar.gz
cd notat_*_linux_amd64
mkdir -p ~/.local/bin
mv notat ~/.local/bin/
```

Check that it works with `notat --version`. If your shell can't find `notat`, add `~/.local/bin` to your `PATH`:

```sh
# bash / zsh
export PATH="$HOME/.local/bin:$PATH"

# fish
fish_add_path ~/.local/bin
```

`checksums.txt` on the release page lets you check the download: `sha256sum -c checksums.txt --ignore-missing`.


### Updating and removing

To update, install the new version the same way. To remove notat, delete the binary. Your notes are never touched; settings are in `~/.config/notat/` if you want those gone too.

## Getting started

```sh
notat
```

On the first start, notat asks where your notes should live. Type a new folder, or an existing one such as an Obsidian vault. notat remembers it. Don't use the notat folder!
If you later choose to remove notat, your notes would be removed also, so use a seperate folder.

A folder of notes is called a **collection**. You can have as many as you like. With more than one, notat starts on a screen where you pick one, or make a new one.

Press **F1** at any time to see every key. **F2** shows a markdown cheatsheet, and **F3** changes the colours.

## Features

**Writing**
- Live preview like Obsidian's editing view: markdown is styled as you type, and the line with the cursor shows the raw text.
- Headings, bold, italic, strikethrough, `==highlights==`, code, quotes, lists, tasks, links and rules.
- Code blocks are coloured by language: C#, Rust and TypeScript so far.
- Coloured sections: a block of text on a black, grey, blue or red background, with an optional title. See below.
- Numbered lists continue on Enter. Tabs stay tabs.
- Undo and redo, word jumps, line numbers.
- Move lines up and down. Edit several lines at once with extra cursors.
- Select with Shift or the mouse, copy to the system clipboard.

**Finding things**
- File tree with folders that fold, like Obsidian's. Numbers sort as numbers, so `Step 2` comes before `Step 10`.
- Find a note or folder by name with fuzzy search.
- Search the text of every note. Results open with the cursor on the match.

**Linking**
- `[[wikilinks]]` in every form Obsidian uses: `[[Note]]`, `[[Folder/Note]]`, `[[Note|text]]` and `[[Note#Heading]]`.
- Typing `[[` suggests notes. Links to notes that don't exist yet are greyed out, and following one creates the note.
- Backlinks: see which notes link to the one you're in.

**Works alongside other tools**
- Notes changed outside notat, by another editor, a sync tool or an AI assistant, show up by themselves within a couple of seconds, or as soon as you switch back to notat.
- New, renamed and deleted notes show up in the file tree too.
- If you have unsaved edits to a note that changed outside, notat asks which version to keep. Loading the new version can be undone.

**Spell checking**
- Misspelled words get a wavy underline, in Danish and in US and British English at the same time.
- Rest the cursor on one and a small list of corrections opens. Enter picks one, and Alt+I ignores the word from now on.
- Code, links, web addresses, tags and words like `GitHub` or `HTML` are left alone.

**Working with many notes**
- Tabs, and two notes side by side.
- Notes always open in a new tab (up to 9) and are saved when you leave them: switching tabs, going to the file tree or closing the tab. Only quitting asks about unsaved changes.
- notat remembers your open notes, cursors and file tree for each collection, and opens them again next time.
- Several collections, with a switcher to jump between them.

**Making it yours**
- Every key can be changed.
- Built-in colour themes, and your own themes in small TOML files.

**Git, if you want it**
- A collection that is a git repository is pulled when it opens.
- One key stages, commits and pushes everything.

## Sections with colour background

Write a block like a code block, with a colour after the opening fence and an optional title:

````markdown
```blue Remember
Text inside is **markdown**, with [[links]] and lists.
```
````

The colours are `black`, `grey`, `blue` and `red`. Each theme has its own version of them, picked so the text is easy to read.

## Keys

The most used keys. F1 in notat lists all of them and can be searched.

| Key | |
|---|---|
| `Ctrl+S` | Save |
| `Ctrl+Q` | Quit |
| `Ctrl+P` | Find note or folder |
| `Ctrl+F` | Search in all notes |
| `Ctrl+O` | Open another collection |
| `Ctrl+B` | Show or hide the file tree |
| `Ctrl+E` | Move between file tree and editor |
| `Ctrl+G` | Follow the link under the cursor |
| `Ctrl+L` | Show backlinks |
| `Alt+1` … `Alt+9` | Go to a tab |
| `Alt+Q` | Close tab |
| `Alt+Shift+T` | Two notes side by side |
| `Alt+Up` / `Alt+Down` | Move line up or down |
| `Alt+Shift+Up` / `Alt+Shift+Down` | Add a cursor above or below |
| `Alt+P` | Git pull |
| `Alt+Shift+P` | Git stage, commit and push |
| `F1` `F2` `F3` | Keys, markdown cheatsheet, themes |

In the file tree: `f` new note, `F` new folder, `r` rename, `d` move to the trash.

<img width="639" height="776" alt="screenshot_20261218_081820-region" src="https://github.com/user-attachments/assets/b4a11d73-6e1a-4354-b223-a903efe82b60" />


## Configuration

Settings live in `~/.config/notat/config.toml`. You never have to touch it, but everything is explained inside. Remove the `#` in front of a line to change it, then restart notat.

```toml
theme = "nord"

# line_numbers = true
# scroll_past_end = 25
# min_pane_width = 40
# tree_width = 30
# spellcheck = true  # false: don't mark misspelled words
# auto_push = false   # true: commit and push 30 seconds after you stop saving (git folders only)

[keybinds]
save = "ctrl+w"
redo = ["ctrl+y", "ctrl+shift+z"]
```

Only the keys you change need to be there. If a key can't be used, for example because two actions share it, notat says so at startup and keeps the default.

## Themes

notat uses your terminal's colours by default, so it already matches your setup. Press **F3** to try another theme: moving through the list shows it right away, Enter keeps it, Esc goes back.

Built in: `notat-dark`, `notat-grey`, `catppuccin-mocha`, `catppuccin-latte`, `gruvbox-dark`, `gruvbox-light`, `nord`, `tokyo-night`, `solarized-dark` and `solarized-light`.

<img width="589" height="549" alt="screenshot_20261218_081935-region" src="https://github.com/user-attachments/assets/bdbffbdc-52f3-4fcc-a88a-440e11f781a3" />

To make your own, press **Ctrl+N** in the theme list. notat writes a copy of the selected theme to `~/.config/notat/themes/`, with every colour listed. A theme can also start from another one and change only a few colours:

```toml
base = "nord"
heading = "#ebcb8b"
link = "12"
```

Colours are hex values or terminal colour numbers (`0` to `255`). Code colours (`code_keyword`, `code_string` and so on) and coloured sections (`section_blue`, `section_blue_text` and so on) can be set the same way.

## Where things are kept

| | |
|---|---|
| Your notes | Plain `.md` files in your collection. Nothing else is written there. |
| Settings | `~/.config/notat/config.toml` |
| Your themes | `~/.config/notat/themes/` |
| Ignored words | `~/.config/notat/ignored.txt`, one per line. Remove a line and restart to have the word marked again. |
| Open notes and cursors | `~/.config/notat/session.toml`. Delete it to start fresh. |
| Deleted notes | Your desktop trash, so they can be restored. |

Hidden folders such as `.obsidian` and `.git` are left alone, and so are files that aren't markdown.

## Good to know

- Developed and tested on Linux with Alacritty. Other systems are untested for now.
- Some terminals keep certain keys for themselves. Alacritty, GNOME Terminal and Konsole use `Ctrl+Shift+F` for their own search, which is why notat searches with `Ctrl+F`.
- Copying uses `wl-copy`, `xclip` or `xsel` when one is installed, and asks the terminal to copy otherwise.
- The line under misspelled words is red in terminals that can colour underlines, and has the text's colour in others. A terminal without wavy underlines may show a plain one, or none.
- Git is optional. notat calls the `git` you already have, and leaves merge conflicts for you to solve outside notat.
- notat checks for changes made outside it every 2 seconds, and when it gets focus. Checking on focus needs a terminal that reports it, as Alacritty does; in tmux, turn on `set -g focus-events on`.

## Limitations

notat is young and does a few things well rather than everything. Worth knowing before you move your notes over:

**Files**
- Only markdown files are shown. Images, PDFs, code files and other attachments stay in the folder but can't be opened from notat.
- When a note changes outside notat while you have unsaved edits to it, you pick one version. The two aren't merged.
- Moving a note to the trash only works when the trash is on the same disk as the note.
- Open notes are remembered when notat quits normally (Ctrl+q). If it's killed or crashes, the last session is lost. Your notes themselves are only lost if they weren't saved.

**Writing**
- No tables, images or embeds (`![[Note]]`) in live preview. They show as plain text.
- Syntax highlighting only for C#, Rust and TypeScript. Other languages show as plain code.
- Coloured sections are notat's own. Obsidian and GitHub show them as plain code blocks.
- A code block inside a coloured section needs `~~~` fences, because a ```` ``` ```` line ends the section.
- The spellchecker knows Danish and English only. A word is correct if either has it, so a Danish typo that is an English word isn't marked. Long Danish compounds can hide a typo too.
- No cut or paste keys of its own. Paste with your terminal's paste key, usually `Ctrl+Shift+V`. To cut, copy and then delete.
- With several cursors, Backspace and Delete stay on their own line, and pasting more than one line goes back to one cursor.

**Links**
- Renaming or moving a note doesn't update the links that point to it.
- No block links (`[[Note#^id]]`), unlinked mentions or graph view.
- Web links can't be opened in the browser from notat.

**Search**
- No find and replace, and no search in only the open note.
- No regex, exact phrases in quotes, or search by tag or front matter.
- Search in notes matches words on the same line only.

**Git**
- Pull happens when a collection opens, or when you ask. Nothing is pushed automatically.
- Push commits every change with an automatic message. There's no way to pick files or write the message.
- Merge conflicts have to be solved outside notat.

More languages for syntax highlighting and Vim-style keys are planned.

## License

MIT. See [LICENSE](LICENSE). The built-in dictionaries have their own licences, see [THIRD_PARTY.md](THIRD_PARTY.md).
