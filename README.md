<!-- markdownlint-disable MD019 MD029 MD033 MD036 MD041 MD060 -->

<div align="center">
  <img src="docs/ov-logo.svg" alt="Project logo" width="360">
</div>

# Feature-rich terminal pager ov

[![Go Reference](https://pkg.go.dev/badge/github.com/noborus/ov)](https://pkg.go.dev/github.com/noborus/ov)
[![Go](https://github.com/noborus/ov/actions/workflows/build.yml/badge.svg)](https://github.com/noborus/ov/actions/workflows/build.yml)

<!-- vscode-markdown-toc -->
* 1. [Feature](#feature)
  * 1.1. [Not supported](#not-supported)
* 2. [Install](#install)
  * 2.1. [deb package](#deb-package)
  * 2.2. [rpm package](#rpm-package)
  * 2.3. [MacPorts (macOS)](#macports-(macos))
  * 2.4. [Homebrew(macOS or Linux)](#homebrew(macos-or-linux))
  * 2.5. [winget(windows)](#winget(windows))
  * 2.6. [pkg (FreeBSD)](#pkg-(freebsd))
  * 2.7. [Arch Linux](#arch-linux)
  * 2.8. [nix (nixOS, Linux, or macOS)](#nix-(nixos,-linux,-or-macos))
  * 2.9. [conda-forge (Linux, windows, or macOS)](#conda-forge-(linux,-windows,-or-macos))
  * 2.10. [Binary](#binary)
  * 2.11. [go install](#go-install)
  * 2.12. [Build from source](#build-from-source)
  * 2.13. [Completion](#completion)
    * 2.13.1. [bash](#bash)
    * 2.13.2. [zsh](#zsh)
    * 2.13.3. [fish](#fish)
    * 2.13.4. [powershell](#powershell)
* 3. [Basic usage](#basic-usage)
* 4. [Usage](#usage)
  * 4.1. [Config](#config)
  * 4.2. [Header](#header)
    * 4.2.1. [Skip](#skip)
  * 4.3. [Vertical header](#vertical-header)
  * 4.4. [Column mode](#column-mode)
  * 4.5. [Header column](#header-column)
  * 4.6. [Column rainbow mode](#column-rainbow-mode)
  * 4.7. [Column width](#column-width)
  * 4.8. [Wrap](#wrap)
    * 4.8.1. [word wrap mode](#word-wrap-mode)
    * 4.8.2. [Display markers](#display-markers)
  * 4.9. [Alternate-Rows](#alternate-rows)
  * 4.10. [Sidebar](#sidebar)
  * 4.11. [Section](#section)
    * 4.11.1. [section example](#section-example)
    * 4.11.2. [hide other sections](#hide-other-sections)
  * 4.12. [Multiple files](#multiple-files)
  * 4.13. [Follow mode](#follow-mode)
    * 4.13.1. [Follow name](#follow-name)
    * 4.13.2. [Follow all mode](#follow-all-mode)
    * 4.13.3. [Follow section mode](#follow-section-mode)
    * 4.13.4. [Sticky follow](#sticky-follow)
  * 4.14. [Exec mode](#exec-mode)
  * 4.15. [Search](#search)
    * 4.15.1. [Pattern](#pattern)
    * 4.15.2. [Filter](#filter)
  * 4.16. [Caption](#caption)
  * 4.17. [Mark](#mark)
    * 4.17.1. [mark by pattern](#mark-by-pattern)
    * 4.17.2. [Specifying a mark](#specifying-a-mark)
  * 4.18. [Watch](#watch)
  * 4.19. [Mouse support](#mouse-support)
    * 4.19.1. [Text selection](#text-selection)
    * 4.19.2. [Wheel scroll](#wheel-scroll)
    * 4.19.3. [Scroll amount configuration](#scroll-amount-configuration)
    * 4.19.4. [Anchor and extend selection](#anchor-and-extend-selection)
  * 4.20. [Multi color highlight](#multi-color-highlight)
  * 4.21. [Plain](#plain)
  * 4.22. [Converter](#converter)
  * 4.23. [Align](#align)
    * 4.23.1. [Shrink](#shrink)
    * 4.23.2. [Right align](#right-align)
  * 4.24. [Jump target](#jump-target)
  * 4.25. [View mode](#view-mode)
    * 4.25.1. [View mode sidebar](#view-mode-sidebar)
    * 4.25.2. [List view modes](#list-view-modes)
  * 4.26. [Output on exit](#output-on-exit)
  * 4.27. [Quit if one screen](#quit-if-one-screen)
  * 4.28. [Suspend](#suspend)
  * 4.29. [Edit](#edit)
  * 4.30. [Save](#save)
  * 4.31. [Ruler](#ruler)
  * 4.32. [Redirect output](#redirect-output)
  * 4.33. [Suppress styles](#suppress-styles)
* 5. [How to reduce memory usage](#how-to-reduce-memory-usage)
  * 5.1. [Regular file (seekable)](#regular-file-(seekable))
  * 5.2. [Other files, pipes(Non-seekable)](#other-files,-pipes(non-seekable))
* 6. [Command option](#command-option)
* 7. [Key bindings](#key-bindings)
  * 7.1. [Ctrl key and corresponding key pairs (commonly treated as the same in terminals)](#ctrl-key-and-corresponding-key-pairs-(commonly-treated-as-the-same-in-terminals))
* 8. [Customize](#customize)
  * 8.1. [Style customization](#style-customization)
    * 8.1.1. [UnderlineStyle](#underlinestyle)
  * 8.2. [Customizing the bottom status line](#customizing-the-bottom-status-line)
    * 8.2.1. [Customizing LeftStatus and RightStatus styles](#customizing-leftstatus-and-rightstatus-styles)
  * 8.3. [Terminal title](#terminal-title)
    * 8.3.1. [Command line usage](#command-line-usage)
    * 8.3.2. [Configuration file](#configuration-file)
    * 8.3.3. [Custom terminal title](#custom-terminal-title)
  * 8.4. [Help and log documentation customization](#help-and-log-documentation-customization)
  * 8.5. [Key binding customization](#key-binding-customization)
  * 8.6. [General configuration](#general-configuration)
* 9. [VS](#vs)
* 10. [Work together](#work-together)
* 11. [Contributing](#contributing)

<!-- vscode-markdown-toc-config
	numbering=true
	autoSave=true
	/vscode-markdown-toc-config -->
<!-- /vscode-markdown-toc -->

##  1. <a name='feature'></a>Feature

* Quickly opens files larger than memory.
* Supports fixed header lines and columns.
* Optimized for tabular text with column mode and customizable column colors.
* Fully customizable shortcut keys and styles.
* Follow mode for real-time updates (like `tail -f` / `tail -F`).
* Exec mode to display command output dynamically.
* Watch mode to monitor file changes periodically.
* Advanced search: incremental, regex, and filter functions.
* Multi-color highlighting for multiple words.
* Supports Unicode and East Asian Width characters.
* Handles compressed files (gzip, bzip2, zstd, lz4, xz).

###  1.1. <a name='not-supported'></a>Not supported

* Does not support syntax highlighting for file types (source code, markdown, etc.)

##  2. <a name='install'></a>Install

###  2.1. <a name='deb-package'></a>deb package

You can download the package from [releases](https://github.com/noborus/ov/releases).

```console
curl -L -O https://github.com/noborus/ov/releases/download/vx.x.x/ov_x.x.x-1_amd64.deb
sudo dpkg -i ov_x.x.x-1_amd64.deb
```

###  2.2. <a name='rpm-package'></a>rpm package

You can download the package from [releases](https://github.com/noborus/ov/releases).

```console
sudo rpm -ivh https://github.com/noborus/ov/releases/download/vx.x.x/ov_x.x.x-1_amd64.rpm
```

###  2.3. <a name='macports-(macos)'></a>MacPorts (macOS)

```console
sudo port install ov
```

###  2.4. <a name='homebrew(macos-or-linux)'></a>Homebrew(macOS or Linux)

```console
brew install ov
```

###  2.5. <a name='winget(windows)'></a>winget(windows)

```console
winget install -e --id noborus.ov
```

###  2.6. <a name='pkg-(freebsd)'></a>pkg (FreeBSD)

```console
pkg install ov
```

###  2.7. <a name='arch-linux'></a>Arch Linux

You can install ov using an [AUR helper](https://wiki.archlinux.org/title/AUR_helpers).

Choose an AUR package:

* [https://aur.archlinux.org/packages/ov](https://aur.archlinux.org/packages/ov) (build and install from latest stable source)
* [https://aur.archlinux.org/packages/ov-bin](https://aur.archlinux.org/packages/ov-bin) (install pre-compiled binary)
* [https://aur.archlinux.org/packages/ov-git](https://aur.archlinux.org/packages/ov-git) (build and install from latest git commit)

###  2.8. <a name='nix-(nixos,-linux,-or-macos)'></a>nix (nixOS, Linux, or macOS)

ov is available as a nix package. You can install it with

```console
nix profile install nixpkgs#ov
```

if you use flakes, or using nix-env otherwise:

```console
nix-env -iA nixpkgs.ov
```

###  2.9. <a name='conda-forge-(linux,-windows,-or-macos)'></a>conda-forge (Linux, windows, or macOS)

ov is available as a conda-forge package. You can install it with

```console
conda install ov -c conda-forge
```

or

```console
pixi global install ov
```

###  2.10. <a name='binary'></a>Binary

You can download the binary from [releases](https://github.com/noborus/ov/releases).

```console
curl -L -O https://github.com/noborus/ov/releases/download/vx.x.x/ov_x.x.x_linux_amd64.zip
unzip ov_x.x.x_linux_amd64.zip
sudo install ov /usr/local/bin
```

###  2.11. <a name='go-install'></a>go install

It will be installed in $GOPATH/bin by the following command.

```console
go install github.com/noborus/ov@latest
```

Or to install the latest commit from master:

```console
go install github.com/noborus/ov@master
```

###  2.12. <a name='build-from-source'></a>Build from source

First of all, clone this repo with either `git clone` or `gh repo clone`, then `cd` to the directory, for example:

```console
git clone https://github.com/noborus/ov.git
cd ov
```

Next, to install to $GOPATH/bin, run the make install command.

```console
make install
```

Or, install it in a PATH location for other users to use
(For example, in /usr/local/bin).

```console
make
sudo install ov /usr/local/bin
```

###  2.13. <a name='completion'></a>Completion

You can generate completion scripts for bash, zsh, fish, and powershell.

####  2.13.1. <a name='bash'></a>bash

```console
ov --completion bash > /etc/bash_completion.d/ov
```

####  2.13.2. <a name='zsh'></a>zsh

```console
ov --completion zsh > /usr/share/zsh/site-functions/_ov
```

For zinit users.

```console
zinit load 'https://github.com/noborus/ov/blob/master/ov.plugin.zsh'
```

####  2.13.3. <a name='fish'></a>fish

```console
ov --completion fish > ~/.config/fish/completions/ov.fish
```

####  2.13.4. <a name='powershell'></a>powershell

```console
ov --completion powershell | Out-String | Invoke-Expression
```

##  3. <a name='basic-usage'></a>Basic usage

ov supports open file name or standard input.

```console
ov filename
```

```console
cat filename|ov
```

You can also explicitly specify standard input as `-`.

```console
cat filename | ov -
```

Used by other commands by setting the environment variable **PAGER**.

```console
export PAGER=ov
```

##  4. <a name='usage'></a>Usage

See the [ov site](https://noborus.github.io/ov/) for more use cases and examples.

> [!NOTE]
> (default key `key`) indicates the key that can be specified even after starting the same function as the command line option.

###  4.1. <a name='config'></a>Config

You can set style and key bindings in the configuration file.

ov will look for a configuration file in the following paths in descending order:

```filepath
$XDG_CONFIG_HOME/ov/config.yaml
$HOME/.config/ov/config.yaml
$HOME/.ov.yaml
```

On Windows:

```filepath
%USERPROFILE%/.config/ov/config.yaml
%USERPROFILE%/.ov.yaml
```

Create a `config.yaml` file in one of the above directories. If the file is in the user home directory, it should be named `.ov.yaml`.

**v0.53.0 and later**

You can generate a default configuration with:

```console
ov --generate-config > ~/.config/ov/config.yaml
```

On Windows (PowerShell):

```powershell
ov --generate-config > $env:USERPROFILE/.config/ov/config.yaml
```

> [!NOTE]
> If you like `less` key bindings, generate it with `--generate-config=less`.

```console
ov --generate-config=less > ~/.config/ov/config.yaml
```

###  4.2. <a name='header'></a>Header

The `--header` (`-H`) (default key `H`) option fixedly displays the specified number of lines.

```console
ov --header 1 README.md
```

[Related styling](#style-customization): `Header` and `HeaderBorder`.

####  4.2.1. <a name='skip'></a>Skip

When used with the `--skip-lines` (default key `Ctrl+s`) option, it hides the number of lines specified by skip and then displays the header.

```console
ov --skip-lines 1 --header 1 README.md
```

###  4.3. <a name='vertical-header'></a>Vertical header

The `--vertical-header` (`-y`) (default key `y`) option fixedly displays the specified number of characters.

```console
ov --vertical-header=4 README.md
```

If you want to specify by column instead of character, see [Header Column](#header-column).

[Related styling](#style-customization): `VerticalHeader` and `VerticalHeaderBorder`.

###  4.4. <a name='column-mode'></a>Column mode

Specify the delimiter with `--column-delimiter`(default key is `d`) and set it to `--column-mode`(default key is `c`) to highlight the column.

```console
ov --column-delimiter "," --column-mode test.csv
```

Regular expressions can be used for the `--column-delimiter`.
Enclose in '/' when using regular expressions.

> [!TIP]
> Use regex delimiters like `/\s+/` for variable whitespace or `/[,;]/` for multiple delimiter characters.

```console
ps aux | ov -H1 --column-delimiter "/\s+/" --column-rainbow --column-mode
```

[Related styling](#style-customization): `ColumnHighlight`,`ColumnRainbow`.

###  4.5. <a name='header-column'></a>Header column

The `--header-column` (`-Y`) (default key is `Y`) option fixedly displays the specified number of columns when `column-mode` is enabled.

```console
ov --column-mode --column-delimiter="," --header-column=2 test.csv
```

When in column-mode, pressing `F` will switch to fixed display for the selected columns up to that point.

[Related styling](#style-customization): `VerticalHeader` and `VerticalHeaderBorder`.

###  4.6. <a name='column-rainbow-mode'></a>Column rainbow mode

You can also color each column individually in column mode.
Specify `--column-rainbow`(default key is `Ctrl+r`) in addition to the `--column-mode` option.

Color customization is possible. Please specify 7 or more colors in `config.yaml`.

```yaml
Style:
  ColumnRainbow:
    - Foreground: "white"
    - Foreground: "aqua"
    - Foreground: "lightsalmon"
    - Foreground: "lime"
    - Foreground: "blue"
    - Foreground: "yellowgreen"
    - Foreground: "red"
```

Style specifications other than `Foreground` can also be specified.

```yaml
Style:
  ColumnRainbow:
    - Foreground: "white"
      Background: "red"
    - Foreground: "aqua"
      Underline: true
    - Foreground: "#ff7f00"
      Background: "blue"
      Bold: true
    - Foreground: "lime"
      Italic: true
    - Foreground: "blue"
      Dim: true
    - Foreground: "yellowgreen"
    - Foreground: "red"
```

[Related styling](#style-customization): `ColumnRainbow`.

###  4.7. <a name='column-width'></a>Column width

The `--column-width` option is designed for **command output with irregular spaces**, such as `ps aux`, `df`, etc.  (default key `Alt+o`).
It automatically **detects and separates columns** without needing a specific delimiter.

```console
ps aux|ov -H1 --column-width --column-rainbow
```

![ps-ov.png](docs/ps-ov.png)

This column-width feature is implemented using [guesswidth](https://github.com/noborus/guesswidth).

###  4.8. <a name='wrap'></a>Wrap

Supports switching between wrapping and not wrapping lines.

The option is `--wrap=char`, specify `--wrap=none` (default key `w`, `W`) if you do not want to wrap.

####  4.8.1. <a name='word-wrap-mode'></a>word wrap mode

*Added in v0.52.0*

Word wrap has been added and the method of specification has changed.

* `-w` or `-w=char`(default): Wrap lines at screen width, breaking anywhere.
* `-w=word`: Wrap lines at screen width, breaking at word boundaries.
* `-w=none`: Disable line wrapping.

Toggle word wrap with default key `Alt+w`.

*Added in v0.55.0*

`--break-indent` applies only in `-w=word` mode. Wrapped-line indentation can
be set with `--break-indent` or the default key `Ctrl+Alt+n`. Use `0` for no
indentation, a positive number for a fixed width, `L` to match the source line's
leading whitespace, or `L+N`/`L-N` to adjust that indentation. `+N` and `-N` are
shorthand for the relative forms.

####  4.8.2. <a name='display-markers'></a>Display markers

*Added in v0.55.0*

Display markers can be enabled with `--sign-mode` or the default key
`Ctrl+Alt+m`. The default value is `0` (no markers). Add the bit values to
enable markers. When wrapping is enabled, `1` displays a break marker (`↳`) at
the start of a wrapped line and `2` displays a continue marker (`↵`) where a
line continues. When wrapping is disabled, `4` displays a truncation marker
(`…`) when a line is cut off.

| Value | Markers enabled | Display example |
|-------|-----------------|-----------------|
| `0`   | None            | `long line` |
| `1`   | `↳`             | `↳ wrapped continuation` |
| `2`   | `↵`             | `line continues ↵` |
| `3`   | `↳` and `↵`     | `line continues ↵`<br>`↳ wrapped continuation` |
| `4`   | `…`             | `truncated line…` |
| `5`   | `↳` and `…`     | `↳ wrapped continuation` or `truncated line…` |
| `6`   | `↵` and `…`     | `line continues ↵` or `truncated line…` |
| `7`   | `↳`, `↵`, and `…` | All applicable markers above |

The `↳` and `↵` markers are shown when line wrapping is enabled; `…` is shown
when wrapping is disabled and a line is truncated. Marker characters and styles
can be customized with `BreakSign`, `ContinueSign`, `TruncSign` and their
corresponding `Style` entries under `General` in the config file.

###  4.9. <a name='alternate-rows'></a>Alternate-Rows

Alternate row styles with the `--alternate-rows`(`-C`) (default key `C`) option
The style can be set with [Style customization](#style-customization).

```console
ov --alternate-rows test.csv
```

[Related styling](#style-customization): `Alternate`.

###  4.10. <a name='sidebar'></a>Sidebar

*Added in v0.51.0*

![sidebar.png](docs/sidebar1.png)

`ov` now supports a sidebar feature, allowing you to display additional information alongside the main content.

The sidebar can show:

* Help (default key `Alt + h`)
* Mark list (default key `Alt + m`)
* Document list (default key `Alt + l`)
* Section list (default key `Alt + u`)
* Style list (default key `Alt + y`) (Added in v0.54.0)

You can toggle the sidebar and switch its mode using keyboard shortcuts or configuration options. The sidebar width is configurable, and its content updates dynamically according to the current mode.

Sidebar scrolling is independent of the main content.
Default keys are:

* up(default key `shift+up`)
* down(default key `shift+down`)
* left(default key `shift+left`)
* right(default key `shift+right`)

You can also specify the sidebar mode via CLI or config(`help`, `marks`, `documents`, `sections`, `styles`).

```console
ov --sidebar-mode=sections --section-delimiter "^#" README.md
```

You can specify the initial sidebar mode via CLI with `--sidebar-mode=string` or by setting it in the config file.
You can set the sidebar width using `SidebarWidth`. This can be specified as a percentage (e.g., `20%`) or as a fixed width in columns (e.g., `30`).

Example:

```yaml
SidebarMode: "marks"  # Open sidebar with this content. Options: "help", "marks", "documents", "sections", "styles", "none".
SidebarWidth: 30      # Width of the sidebar. Can be specified in percentage or fixed width (e.g., "30" for 30 columns).
```

If you use `ov` as your man pager, `man` formats the page before passing it to
`ov`. Opening a sidebar makes the content pane narrower, but `ov` cannot
reflow the line breaks already inserted by the formatter. On systems with
man-db, reserve room for the default 20% sidebar when launching `man`:

```sh
cols=$(tput cols)
MANWIDTH=$((cols * 80 / 100)) man printf
```

Adjust the width for a custom `SidebarWidth`. After resizing the terminal,
rerun `man` to format the page for the new width.

###  4.11. <a name='section'></a>Section

You can specify a section delimiter using `--section-delimiter` (default key `Alt+d`).

This allows you to move between sections (default keys `space` and `^`).

The specified line will also be treated as a **section header** and will remain fixed at the specified position until the next section appears at the specified position.

The start of the section can be adjusted with `--section-start`(default key `Ctrl+F3`, `Alt+s`).

![section.png](docs/section.png)

The `--section-delimiter` is written in a regular expression (for example: "^#").
(Line breaks are not included in matching lines).

For example, if you specify "^diff" for a diff that contains multiple files,
you can move the diff for each file.

The number of lines in section-header can be changed.
You can specify the number of lines using the `--section-header-num` option or key input(default key `F7`).

The specified section can be viewed in the section list in the [Sidebar](#sidebar)(default key `Alt+u`).

####  4.11.1. <a name='section-example'></a>section example

This is an example of using the `git` pager.

```gitconfig
[pager]
  diff = "ov -F --section-delimiter '^diff'"
  log = "ov -F --section-delimiter '^commit' --section-header-num 3"
```

[Related styling](#style-customization): `SectionLine`.

####  4.11.2. <a name='hide-other-sections'></a>hide other sections

If you specify `--hide-other-section`(default key `Alt+-`), only the current section is displayed.

```console
ov --section-delimiter "^#" --hide-other-section README.md
```

This is just hidden, so it will be displayed when you move to the next section.

###  4.12. <a name='multiple-files'></a>Multiple files

`ov` can also open multiple files.

```console
ov file1 file2
```

You can include standard input in the file list by specifying `-`.

```console
command | ov - file1 file2
```

Multiple files are each opened as a document and can be navigated using the Next Document `]` key (default), Previous Document `[` key (default).

Specified multiple files can also be displayed in the document list in the [Sidebar](#sidebar)(default key `alt + l`).

Related Styling: [Customizing the bottom status line](#customizing-the-bottom-status-line).

###  4.13. <a name='follow-mode'></a>Follow mode

`--follow-mode`(`-f`)(default key `Ctrl+f`) prints appended data and moves to the bottom line (like `tail -f`).

```console
ov --follow-mode /var/log/syslog
```

```console
(while :; do echo random-$RANDOM; sleep 0.1; done;)|./ov  --follow-mode
```

####  4.13.1. <a name='follow-name'></a>Follow name

> [!TIP]
> Use `--follow-name` instead of `--follow-mode` when files might be rotated (like log files). This ensures you continue following the new file even if the original is moved or deleted.

You can specify the file name to follow with `--follow-name`(like `tail -F`).
Monitor file names instead of file descriptors.

```console
ov --follow-name /var/log/nginx/access.log
```

####  4.13.2. <a name='follow-all-mode'></a>Follow all mode

`--follow-all`(`-A`)(default key `Ctrl+a`) is the same as follow mode, it switches to the last updated file if there are multiple files.

```console
ov --follow-all /var/log/nginx/access.log /var/log/nginx/error.log
```

####  4.13.3. <a name='follow-section-mode'></a>Follow section mode

Use the `--follow-section`(default key `F2`) option to follow by section.
Follow mode is line-by-line, while follow section mode is section-by-section.
Follow section mode displays the bottom section.
The following example is displayed from the header (#) at the bottom.

```console
ov --section-delimiter "^#" --follow-section README.md
```

> [!NOTE]
> [Watch](#watch) mode is a mode in which `--follow-section` and `--section-delimiter "^\f"` are automatically set.

####  4.13.4. <a name='sticky-follow'></a>Sticky follow

Follow mode uses **Sticky follow** by default. In Sticky follow mode, when you move up from the bottom, follow mode temporarily pauses. Follow mode resumes automatically when you return to the bottom of the file.

This behavior allows you to:

* Scroll up to examine previous content without losing your position
* Automatically resume following new content when you return to the bottom
* Maintain context while monitoring live files

**Visual Indicators:**

When follow mode is paused, you'll see visual indicators to help you understand the current state:

* `||` appears at the beginning of the status line to indicate that follow mode is paused
* The line where follow mode was paused is highlighted with the `PauseLine` style

You can disable Sticky follow by setting `DisableStickyFollow: true` in your configuration file:

```yaml
General:
  DisableStickyFollow: true
```

[Related styling](#style-customization): `PauseLine`.

###  4.14. <a name='exec-mode'></a>Exec mode

Exec mode captures the output of a command and displays it in `ov`.
It works similarly to `watch`, but with advanced paging features.

Use the `--exec` (`-e`) option to run the command and display stdout/stderr separately.

> [!TIP]
> When using `--exec`, you must insert `--` to separate ov's options from the command you want to run.
> Everything after `--` is interpreted as the command and its arguments.

```console
ov --exec -- ls -l
```

Shows the stderr screen as soon as an error occurs, when used with `--follow-all`.

```console
ov --follow-all --exec -- make
```

In exec mode (other than Windows) the output is opened by opening a `pty`.
Therefore, the command is likely to be printed in color.

```console
ov --exec -- eza -l
```

It is useful to use the `--notify-eof` option together with exec mode to get notified when the command finishes.
This is especially helpful for long-running commands like make.

```console
ov --notify-eof --exec -- make
```

###  4.15. <a name='search'></a>Search

Search by forward search `/` key(default) or the backward search `?` key(default).
Search can be toggled between incremental search, regular expression search, and case sensitivity.
Displayed when the following are enabled in the search input prompt:

|         Function          | display | (Default)key |     command option     |    config file     |
|---------------------------|---------|--------------|------------------------|--------------------|
| Incremental search        | (I)     | Alt+i        | --incsearch            | Incsearch          |
| Regular expression search | (R)     | Alt+r        | --regexp-search        | RegexpSearch       |
| Case-sensitive            | (Aa)    | Alt+c        | -i, --case-sensitive   | CaseSensitive      |
| Smart case-sensitive      | (S)     | Alt+s        | --smart-case-sensitive | SmartCaseSensitive |

Specify true/false in config file.

```config.yaml
CaseSensitive: false
RegexpSearch: false
Incsearch: true
SmartCaseSensitive: true
```

[Related styling](#style-customization): `SearchHighlight`

####  4.15.1. <a name='pattern'></a>Pattern

The pattern option allows you to specify a search at startup.

```console
ov --pattern install README.md
```

####  4.15.2. <a name='filter'></a>Filter

Filter input is possible using the `&` key(default).
The filter input creates a new document only for the lines that match the filter.

Move next document `]` and previous document `[` key(default) allow you to move between the filter document and the original document.

The `K`(`shift+k`) key (default) closes all documents created by the filter.

You can also specify a filter using the command line option `--filter`.

```console
ov --filter "install" README.md
```

The filter is a regular expression.

```console
ov --filter "^#" README.md
```

You can also filter for lines that do not match the specified pattern.

If you press `!` on `&` while inputting a filter, non-matching lines will be targeted.

The command line option for this can be specified with `--non-match-filter`.

```console
ov --non-match-filter info /var/log/syslog
```

If you specify both a `filter` option and the [Quit if one screen](#quit-if-one-screen) option,
the command will display the results of the filter and then quit if the results fit on one screen.

```console
$ ps aux|ov -H1 --filter postgres --quit-if-one-screen
USER         PID %CPU %MEM    VSZ   RSS TTY      STAT START   TIME COMMAND
postgres    1589  0.0  0.0 221992 29952 ?        Ss   Jul24   0:02 /usr/lib/postgresql/14/bin/postgres -D /var/lib/postgresql/14/main -c config_file=/etc/postgresql/14/main/postgresql.conf
postgres    1624  0.0  0.0 222104  9544 ?        Ss   Jul24   0:00 postgres: 14/main: checkpointer
postgres    1626  0.0  0.0 221992  8392 ?        Ss   Jul24   0:00 postgres: 14/main: background writer
postgres    1627  0.0  0.0 221992 11464 ?        Ss   Jul24   0:00 postgres: 14/main: walwriter
postgres    1628  0.0  0.0 222560  9928 ?        Ss   Jul24   0:01 postgres: 14/main: autovacuum launcher
postgres    1629  0.0  0.0  76728  7112 ?        Ss   Jul24   0:01 postgres: 14/main: stats collector
postgres    1631  0.0  0.0 222420  8904 ?        Ss   Jul24   0:00 postgres: 14/main: logical replication launcher
noborus   193766  0.0  0.0 1603756 7552 pts/0    Rl+  10:37   0:00 ov -H1 -F --filter postgres
```

###  4.16. <a name='caption'></a>Caption

You can specify a caption instead of the file name in status line to display it.

```console
ls -alF|ov --caption "ls -alF"
```

It can also be specified as an environment variable.

```console
export OV_CAPTION="ls -alF"
ls -alF|ov
```

###  4.17. <a name='mark'></a>Mark

Mark the display position with the `m` key(default).
The mark is decorated with `MarkLine` and `MarkStyleWidth`.

Marks can be erased individually with the `M` key(default).
It is also possible to delete all marks with the `ctrl + delete` key(default).

The specified marks can be displayed in the mark list in the [Sidebar](#sidebar)(default key `alt + m`).

[Related styling](#style-customization): `MarkLine`.

####  4.17.1. <a name='mark-by-pattern'></a>mark by pattern

You can use mark by pattern to mark all lines that match the search(default key `*`).
This will enter pattern input mode and, when you press `Enter`, mark all lines
that match the pattern.

Use `--mark-by-pattern` to mark matching lines when `ov` starts.

####  4.17.2. <a name='specifying-a-mark'></a>Specifying a mark

Use the `>`next and `<`previous (default) key to move to the marked position.
You can also enter mark specify mode with `,` (default) and select a mark by
number. There are two input styles: enter the number directly, or enter a
relative offset like `+N`/`-N` from the current mark. When you press `,`, the
mark list sidebar opens automatically along with number input mode.

###  4.18. <a name='watch'></a>Watch

`ov` has a watch mode that reads the file every N seconds and adds it to the end.
When you reach EOF, add '\f' instead.
Use the `--watch`(`-T`) option.
Go further to the last section.
The default is 'section-delimiter', so the last loaded content is displayed.

for example.

```console
ov --watch 1 /proc/meminfo
```

###  4.19. <a name='mouse-support'></a>Mouse support

The `ov` supports mouse input for text selection, scrolling, and other interactions.
This can be disabled with the option `--disable-mouse` (default keys for toggling mouse support are `Ctrl+Alt+r`).

If mouse support is enabled, tabs and line breaks will be interpreted correctly when copying.

If your terminal supports `OSC52`, it is recommended to use `OSC52` for clipboard operations(default).
Set `ClipboardMethod` to `OSC52` in the configuration file (`config.yaml`):

> [!TIP]
> Use `OSC52` method if you're working over SSH or in terminal multiplexers like tmux/screen where traditional clipboard tools might not work.

```yaml
ClipboardMethod: "OSC52"
```

This method is useful in environments where `OSC52` is supported by the terminal.

If your terminal does not support `OSC52`, or if you do not want to use `OSC52`,
set `ClipboardMethod` to `system` to use [atotto/clipboard](https://github.com/atotto/clipboard)
for clipboard operations.

In Linux/Unix environments, this requires the `xclip` or `xsel` command.

```yaml
ClipboardMethod: "system"
```

Selecting the range with the mouse and then left-clicking will copy it to the clipboard.

Pasting in `ov` is done with the middle button.
In other applications, it is pasted from the clipboard (often by pressing the right-click).

When mouse support is enabled, `ov` handles the mouse and the terminal's own text selection is disabled.
This is normal, but it means that the terminal may not copy the text unless `ov` can write to the clipboard.

To use the terminal's native selection instead, hold `Shift` while dragging, or disable mouse support with `--disable-mouse` (`Ctrl+Alt+r`).

####  WSL and Windows Terminal

Windows Terminal supports copying through `OSC52`.
Older versions of Windows Terminal do not advertise this support, so `ov` may not detect it automatically.
When the system clipboard is unavailable, `ov` falls back to `OSC52`.
If copying still does not work, set the clipboard method explicitly:

```yaml
ClipboardMethod: "OSC52"
```

If `OSC52` is not available in your terminal, `ov` falls back to the system clipboard.
In WSL this may require a clipboard tool such as `xclip` or `xsel`, or a WSL version with Windows clipboard integration.

####  4.19.1. <a name='text-selection'></a>Text selection

The mouse supports intelligent text selection for improved productivity:

* **Single click**: Place cursor and start text selection by dragging
* **Double click**: Select the word under the cursor
* **Triple click**: Select the entire line under the cursor

These selection methods work seamlessly with the clipboard functionality. After making a selection with double or triple click, the selected text is automatically copied to the clipboard.

####  4.19.2. <a name='wheel-scroll'></a>Wheel scroll

When mouse support is enabled, you can use the mouse wheel for navigation:

* **Vertical scrolling**: Use the mouse wheel to scroll up and down
* **Horizontal scrolling**: Use `Shift + wheel` to scroll left and right

####  4.19.3. <a name='scroll-amount-configuration'></a>Scroll amount configuration

You can customize the scroll amounts using command-line options or configuration file settings:

####  4.19.4. <a name='anchor-and-extend-selection'></a>Anchor and extend selection

*Added in v0.50.0*

You can now use "Anchor and Extend Selection" with the mouse:

* **Set Anchor**: Left-click to set an anchor point.
* **Extend Selection**: After setting an anchor, use `Alt+Click` or right-click to extend the selection from the anchor to the clicked position and copy the selected range.
* **Clear Anchor**: If no selection is created, double-click will clear the anchor.
* **Anchor Highlight**: When there is no selection, the anchor point is visually highlighted (reverse style).

This feature enables flexible, editor-like selection and copy operations using the mouse.

**Vertical Scroll Amount:**

* Command-line: Not directly configurable (uses system default)
* Config file: Set `VScrollLines` in the `General` section

```yaml
General:
  VScrollLines: 3
```

**Horizontal Scroll Amount:**

Command-line: --hscroll-width (e.g., --hscroll-width "20%" or --hscroll-width "10")
Config file: Set HScrollWidth in the General section

```yaml
General:
  HScrollWidth: "10%"  # Percentage of screen width
  # or
  HScrollWidth: "20"   # Specific number of columns
```

###  4.20. <a name='multi-color-highlight'></a>Multi color highlight

This feature styles multiple words individually.
`.`key(default) enters multi-word input mode.
Enter multiple words (regular expressions) separated by spaces.

For example, `error info warn debug` will color errors red, info cyan, warn yellow, and debug magenta.

It can also be specified with the command line option `--multi-color`(`-M`)(default key `.`).
For command line options, pass them separated by ,(comma).

For example:

```console
ov --multi-color "ERROR,WARN,INFO,DEBUG,not,^.{24}" access.log
```

![multi-color.png](https://raw.githubusercontent.com/noborus/ov/master/docs/multi-color.png)

Color customization is possible. Please specify 7 or more colors in config.yaml.

```yaml
Style:
  MultiColorHighlight:
    - Foreground: "red"
      Reverse: true
    - Foreground: "aqua"
      Underline: true
    - Foreground: "yellow"
      Background: "blue"
    - Foreground: "fuchsia"
    - Foreground: "lime"
    - Foreground: "blue"
    - Foreground: "#c0c0c0"
```

[Related styling](#style-customization): `MultiColorHighlight`.

###  4.21. <a name='plain'></a>Plain

Disables the decoration of the text, such as color and style, and displays it in plain text.
Use Plain when you want to remove all decorations at once. If you only want to disable specific styles, use [Suppress styles](#suppress-styles) instead.
The option is `--plain` (or `-p`) (default key `Ctrl+e`).

###  4.22. <a name='converter'></a>Converter

Converter selects the engine to convert and display the text.
Usually, the escape sequence is interpreted and displayed by `es` (default).
`raw` displays as it is without interpreting the escape sequence.

You can specify the `--converter` option with `[es|raw|align]`,
and you can also specify the `--raw`, `--align`([Align](#align)) option as a shortcut option.

> [!NOTE]
> `raw` also displays the character string of the escape sequence,
> but be aware that [Plain](#plain) hides the decoration after interpreting the escape sequence.

###  4.23. <a name='align'></a>Align

The `--align` option adjusts column widths to improve readability for **irregularly formatted tabular data**, such as CSV files with misaligned columns.

Example:

```console
ov --column-mode --align test.csv
```

```csv
c1,c2,c3
a,b,c
aaaaaaaaaaaaaaaaaaaa,bb,cc
aa,bbbbbbbbbbbbbb,cc
aa,bb,cccccccccccccccccccccc
```

After applying --align:

![ov-align](docs/ov-align.png)

Align can also shrink column.

####  4.23.1. <a name='shrink'></a>Shrink

Align allows columns to be shrunk and stretched by toggling with the (default key `s`).

![ov-column-shrink](docs/ov-column-shrink.gif)

To change the character displayed when columns are shrunk, set ShrinkChar in the configuration file:

```yaml
ShrinkChar: '.'
```

####  4.23.2. <a name='right-align'></a>Right align

Columns displayed by alignment are left-justified. Columns can be right-aligned (default key Alt+a).

###  4.24. <a name='jump-target'></a>Jump target

You can specify the lines to be displayed in the search results.
This function is similar to `--jump-target` of `less`.
Positive numbers are displayed downwards by the number of lines from the top(1).
Negative numbers are displayed up by the number of lines from the bottom(-1).
. (dot) can be used to specify a percentage. .5 is the middle of the screen(.5).
You can also specify a percentage, such as (50%).

This option can be specified with `--jump-target`(or `-j`) (default key `j`).

If `section` is specified as the `--jump-target`, the display will start from the beginning of the section as much as possible
and the jump-target will be changed.

```console
ov --section-delimiter "^#" --jump-target section README.md
```

[Related styling](#style-customization): `JumpTargetLine`.

###  4.25. <a name='view-mode'></a>View mode

A view mode is a named set of options under `Mode` in `ov.yaml`.
A mode can set both viewing options, such as the header row count or column
delimiter, and [styles](#style-customization). Put settings shared across modes
under `General` and styles specific to a mode under that mode's `Style` key.

For example, the `csv` mode below uses a comma delimiter and displays the
header in bold yellow. Select a mode at startup with `--view-mode` or press
`p` to select one in the pager.

```console
ov --view-mode csv test.csv
```

```ov.yaml
Mode:
  p:
    Header: 2
    AlternateRows: true
    ColumnMode: true
    LineNumMode: false
    Wrap: "character"
    ColumnDelimiter: "|"
    ColumnRainbow: true
  m:
    Header: 3
    AlternateRows: true
    ColumnMode: true
    LineNumMode: false
    Wrap: "character"
    ColumnDelimiter: "|"
  csv:
    Header: 1
    AlternateRows: true
    ColumnMode: true
    LineNumMode: false
    Wrap: "character"
    ColumnDelimiter: ","
    ColumnRainbow: true
    Style:
      Header:
        Foreground: "yellow"
        Bold: true
```

####  4.25.1. <a name='view-mode-sidebar'></a>View mode sidebar

*Added in v0.52.0*

When you press `p` to enter view mode selection, a sidebar automatically opens and displays the list of available view modes with their index numbers. You can select a mode either by name or by its number.

*Added in v0.56.0* Press `ctrl+alt+p` to reset the current view mode to the `General` settings.

![view mode sidebar](docs/sidebar2.png)

####  4.25.2. <a name='list-view-modes'></a>List view modes

The `--list-view-modes` option outputs a list of available view modes defined in the configuration file.

```sh
ov --config ov.yaml --list-view-modes
```

Example output:

```plaintext
general
markdown
mysql
psql
```

This is useful for checking predefined view modes and their configurations.

###  4.26. <a name='output-on-exit'></a>Output on exit

`--exit-write`, `-X`(default key `Q`) option prints the current screen on exit.
This looks like the display remains on the console after the ov is over.

By default, it outputs the amount of the displayed screen **with all decorations**, such as search highlights, as it appears on the screen.

```console
ov -X README.md
```

If you want to revert to the previous behavior (outputting the original text without decorations), set IsWriteOriginal: true in the configuration file.

```yaml
IsWriteOriginal: true
```

You can change how much is written using `--exit-write-before` and `--exit-write-after`(default key `Ctrl+q`).
`--exit-write-before`

`--exit-write-before` specifies the number of lines before the current position(top of screen).
`--exit-write-before 3` will output from 3 lines before.

`--exit-write-after` specifies the number of lines after the current position (top of screen).

`--exit-write-before 3 --exit-write-after 3` outputs 6 lines.

###  4.27. <a name='quit-if-one-screen'></a>Quit if one screen

The `--quit-if-one-screen`, `-F` option allows the program to exit immediately if the content fits within one screen.
This can be useful when you only want to view small files or when you want to quickly check the content without scrolling.

If you want to enable this option by default, set `QuitSmall` to `true` in the configuration file.

```yaml
QuitSmall: true
```

###  4.28. <a name='suspend'></a>Suspend

You can suspend ov with `Ctrl+z`(default key).
Normally, you can resume from suspend by typing `fg`.

```console
suspended ov (use 'fg' to resume)
```

On Windows or if the environment variable `OV_SUBSHELL` is set, `exit` instead of `fg`.
The process actually starts a subshell without suspending.

```console
suspended ov (use 'exit' to resume)
```

###  4.29. <a name='edit'></a>Edit

You can edit the currently displayed file with your preferred editor by pressing the default key `Alt+v`.

If the file is not a regular file (for example, when viewing input from a pipe or standard input), a temporary file is created and passed to the editor for editing. This ensures that you can still edit the content even if the original input is not seekable.

The editor command is determined by the `OVEDIT` or `EDITOR` environment variable, or by the `Editor` setting in the configuration file.

You can use `%f` and `%d` as arguments in the editor command:

* `%f` will be replaced with the current file name.
* `%d` will be replaced with the current line number.

For example:

```env
OVEDIT="vim +%d %f"
```

This will open the current file in `vim` at the specified line number.

###  4.30. <a name='save'></a>Save

If the file input is via a pipe, you can save it by pressing the `save buffer` (default `S`) key.

This will put you in input mode, so enter the file name.
Only the buffer currently in memory is saved.

```ov:prompt
(Save)file:savefile.txt
```

If the file name already exists, select `Overwrite`, `Append`, or `Cancel`.

```ov:prompt
overwrite? (O)overwrite, (A)append, (N)cancel
```

###  4.31. <a name='ruler'></a>Ruler

The `--ruler` option displays a ruler at the top of the screen to help you see the column positions. (default key `Alt+Shift+F9`)

* `--ruler` or `--ruler=1`: Displays a relative ruler that moves with horizontal scrolling.
* `--ruler=2`: Displays an absolute ruler that does not move with horizontal scrolling.
* `--ruler=0`: Disables the ruler (default).

```console
ov --ruler README.md
ov --ruler=2 README.md
```

![ov-ruler.png](docs/ov-ruler.png)

[Related styling](#style-customization): `Ruler` .

###  4.32. <a name='redirect-output'></a>Redirect output

By default, `ov` does not show the screen when output is redirected.
To force display, use the `--force-screen` option:

```console
ov --force-screen filename > output.txt
```

###  4.33. <a name='suppress-styles'></a>Suppress styles

*Added in v0.54.0*

Syntax highlighting and other styles (including those represented by escape sequences) can be enabled or disabled individually.
This is especially useful when `ov` is used as a pager from syntax-highlighting tools such as `bat`.
Unlike [Plain](#plain), this feature does not remove all decoration at once; it lets you selectively suppress only the styles you do not want.

After startup, press `o` (default key) to enter `Toggle styles:` input mode.
In this mode, the sidebar shows a numbered list of available styles (indices start at 0).
Specify styles by the numbers shown in the sidebar labels.

* Use commas to select multiple items: `1,3,5`
* Use hyphens for ranges: `4-9`
* You can combine both forms: `1,3-5,9`

Special commands are also available in `Toggle styles:` input:

* `o`: disable all styles
* `a`: enable all styles
* `i`: invert all styles

You can combine special commands and numeric selections in one input.
For example:

* `o1-3` disables all styles, then enables styles 1 through 3
* `i2` inverts all styles, then toggles style 2 again

![ov-styles.png](docs/ov-styles.png)

##  5. <a name='how-to-reduce-memory-usage'></a>How to reduce memory usage

`ov` does not load everything into memory.
The first chunk from the beginning to the 10,000th line is loaded into memory
and never freed.
Therefore, files with less than 10,000 lines do not change behavior.

The `--memory-limit` option can be used to limit the chunks loaded into memory.
Memory limits vary by file type.

Also, go may use a lot of memory until the memory is freed by GC.
Also consider setting the environment variable `GOMEMLIMIT`.

```console
export GOMEMLIMIT=100MiB
```

###  5.1. <a name='regular-file-(seekable)'></a>Regular file (seekable)

![regular file memory](docs/ov-file-mem.png)

Normally large (10,000+ lines) files are loaded in chunks when needed. It also frees chunks that are no longer needed.
If `--memory-limit` is not specified, it will be limited to 100.

```console
ov --memory-limit-file 3 /var/log/syslog
```

Specify `MemoryLimit` in the configuration file.

```yaml
MemoryLimitFile: 3
```

You can also use the `--memory-limit-file` option and the `MemoryLimitFile` setting for those who think regular files are good memory saving.

###  5.2. <a name='other-files,-pipes(non-seekable)'></a>Other files, pipes(Non-seekable)

![non-regular file memory](docs/ov-mem-mem.png)

Non-seekable files and pipes cannot be read again, so they must exist in memory.

If you specify the upper limit of chunks with `--memory-limit` or `MemoryLimit`,
it will read up to the upper limit first, but after that,
when the displayed position advances, the old chunks will be released.
Unlimited if `--memory-limit` is not specified.

```console
cat /var/log/syslog | ov --memory-limit 10
```

It is recommended to put a limit in the config file as you may receive output larger than memory.

```yaml
MemoryLimit: 1000
```

##  6. <a name='command-option'></a>Command option

| Short |                    Long                    |                                                        Purpose                                                        |
|-------|--------------------------------------------|-----------------------------------------------------------------------------------------------------------------------|
| -l,   | --align                                    | align the output columns for better readability                                                                       |
| -C,   | --alternate-rows                           | highlight even and odd rows in alternating colors                                                                     |
|       | --break-indent string                      | indent width for wrapped lines (default "0")                                                                          |
|       | --caption string                           | override the status line file name with a custom label                                                                |
| -i,   | --case-sensitive                           | case-sensitive in search                                                                                              |
| -d,   | --column-delimiter character               | column delimiter character (default ",")                                                                              |
| -c,   | --column-mode                              | split content into columns at the delimiter                                                                           |
|       | --column-rainbow                           | colorize each column with a distinct color                                                                            |
|       | --column-width                             | column mode using fixed-width fields instead of a delimiter                                                           |
|       | --completion string                        | generate completion script [bash\|zsh\|fish\|powershell]                                                              |
|       | --config file                              | config file (default is $XDG_CONFIG_HOME/ov/config.yaml)                                                              |
|       | --converter string                         | content processing mode [es\|raw\|align\|wordwrap] (default "es")                                                     |
|       | --debug                                    | debug mode                                                                                                            |
|       | --disable-column-cycle                     | keep column cursor from wrapping to the first column                                                                  |
|       | --disable-mouse                            | disable mouse support                                                                                                 |
| -e,   | --exec                                     | run command and display its output; use '--' to separate ov flags from command arguments (e.g., 'ov --exec -- ls -l') |
| -X,   | --exit-write                               | output the current screen when exiting                                                                                |
| -a,   | --exit-write-after int                     | extra lines below the current view to output on exit                                                                  |
| -b,   | --exit-write-before int                    | extra lines above the current view to output on exit                                                                  |
|       | --filter string                            | show only lines matching this pattern                                                                                 |
| -A,   | --follow-all                               | follow multiple files and show the most recently updated one                                                          |
| -f,   | --follow-mode                              | monitor file and display new content as it is written                                                                 |
|       | --follow-name                              | follow by file name mode; survives log rotation                                                                       |
|       | --follow-section                           | follow mode: jump to the most recently updated section                                                                |
|       | --force-screen                             | display screen even when redirecting output                                                                           |
|       | --generate-config string                   | print a sample config file to stdout [default\|less]                                                                  |
| -H,   | --header int                               | number of lines to pin as a fixed header                                                                              |
| -Y,   | --header-column int                        | number of columns to display as a vertical header                                                                     |
| -h,   | --help                                     | help for ov                                                                                                           |
|       | --help-key                                 | list all key bindings                                                                                                 |
|       | --hide-other-section                       | hide all sections except the current one                                                                              |
|       | --hscroll-width [int\|int%\|.int]          | width to scroll horizontally [int\|int%\|.int] (default "10%")                                                        |
|       | --incsearch[=true\|false]                  | incremental search (default true)                                                                                     |
| -j,   | --jump-target [int\|int%\|.int\|'section'] | jump target [int\|int%\|.int\|'section']                                                                              |
| -n,   | --line-number                              | show line numbers                                                                                                     |
|       | --list-view-modes                          | list available view modes defined in the configuration file                                                           |
|       | --mark-by-pattern string                   | mark lines matching this pattern                                                                                      |
|       | --memory-limit int                         | maximum chunks to keep in memory (-1 for unlimited) (default -1)                                                      |
|       | --memory-limit-file int                    | maximum chunks to keep in memory per file (default 100)                                                               |
| -M,   | --multi-color strings                      | highlight words or patterns in distinct colors (e.g., "ERROR,WARNING")                                                |
|       | --non-match-filter string                  | hide lines matching this pattern                                                                                      |
|       | --notify-eof int                           | notify at the end of the file                                                                                         |
|       | --pattern string                           | initial search pattern applied on startup                                                                             |
| -p,   | --plain                                    | strip ANSI colors and styles from the content                                                                         |
| -F,   | --quit-if-one-screen                       | quit if the output fits on one screen                                                                                 |
| -r,   | --raw                                      | show escape sequences as literal text                                                                                 |
|       | --regexp-search                            | treat search patterns as regular expressions                                                                          |
|       | --ruler int                                | display ruler (=0: none, =1: relative, =2: absolute)                                                                  |
|       | --section-delimiter regexp                 | regexp marking section boundaries (e.g., "^#")                                                                        |
|       | --section-header                           | pin the section delimiter line as a fixed header                                                                      |
|       | --section-header-num int                   | number of section header lines (default 1)                                                                            |
|       | --section-start int                        | line offset from the section delimiter where content begins                                                           |
|       | --set-terminal-title                       | update the terminal title bar with the current file name                                                              |
|       | --sidebar-mode string                      | open sidebar with this content [help\|marks\|documents\|sections\|styles]                                             |
|       | --sign-mode int                            | display markers as a bitmask: 1=break, 2=continue, 4=trunc                                                            |
|       | --skip-extract                             | read compressed files as raw bytes without decompressing                                                              |
|       | --skip-lines int                           | number of lines to skip at the top of each file                                                                       |
|       | --smart-case-sensitive                     | case-insensitive unless the pattern contains uppercase letters                                                        |
|       | --status-line[=true\|false]                | show the status line at the bottom (default true)                                                                     |
| -x,   | --tab-width int                            | tab stop width (default 8)                                                                                            |
| -v,   | --version                                  | display version information                                                                                           |
| -y,   | --vertical-header int                      | number of characters to display as a vertical header                                                                  |
| -m,   | --view-mode string                         | apply predefined settings for a specific mode                                                                         |
| -T,   | --watch seconds                            | re-read and refresh the view every N seconds                                                                          |
| -w,   | --wrap string                              | wrap long lines [char\|word]                                                                                          |

It can also be changed after startup.

##  7. <a name='key-bindings'></a>Key bindings

|              Key              |                                Action                                 |
|-------------------------------|-----------------------------------------------------------------------|
| **General**                   |                                                                       |
| [Escape], [q]                 | * quit                                                                |
| [Ctrl+c]                      | * cancel                                                              |
| [Q]                           | * output screen and quit                                              |
| [Ctrl+q]                      | * set before/after range for output and quit                          |
| [Alt+Shift+F8]                | * toggle writing original content (instead of current screen) on exit |
| [Ctrl+z]                      | * suspend                                                             |
| [Alt+v]                       | * edit current document                                               |
| [h], [Ctrl+F1], [Ctrl+Alt+c]  | * display help screen                                                 |
| [Ctrl+F2], [Ctrl+Alt+e]       | * display log screen                                                  |
| [Ctrl+l]                      | * redraw the screen                                                   |
| [Ctrl+f]                      | * follow mode toggle                                                  |
| [Ctrl+a]                      | * follow all mode toggle                                              |
| [Ctrl+F8], [Ctrl+Alt+r]       | * enable/disable mouse                                                |
| [S]                           | * save buffer to file                                                 |
| **Moving**                    |                                                                       |
| [Enter], [Down], [Ctrl+n]     | * forward by one line                                                 |
| [Up], [Ctrl+p]                | * backward by one line                                                |
| [Home]                        | * go to top of document                                               |
| [End]                         | * go to end of document                                               |
| [PageDown], [Ctrl+v]          | * forward by page                                                     |
| [PageUp], [Ctrl+b]            | * backward by page                                                    |
| [Ctrl+d]                      | * forward a half page                                                 |
| [Ctrl+u]                      | * backward a half page                                                |
| [Left]                        | * scroll left                                                         |
| [Right]                       | * scroll right                                                        |
| [Ctrl+Left]                   | * scroll left half screen                                             |
| [Ctrl+Right]                  | * scroll right half screen                                            |
| [Alt+Left]                    | * scroll left specified width                                         |
| [Alt+Right]                   | * scroll right specified width                                        |
| [Shift+Home]                  | * go to beginning of line                                             |
| [Shift+End]                   | * go to end of line                                                   |
| [g]                           | * go to line (number, `.n`, or `n%`)                                  |
| [,]                           | * go to mark number                                                   |
| **Sidebar**                   |                                                                       |
| [Alt+h]                       | * toggle help in sidebar                                              |
| [Alt+m]                       | * toggle mark list in sidebar                                         |
| [Alt+l]                       | * toggle document list in sidebar                                     |
| [Alt+u]                       | * toggle section list in sidebar                                      |
| [Alt+y]                       | * toggle style usage list in sidebar                                  |
| [Shift+Up]                    | * scroll up in sidebar                                                |
| [Shift+Down]                  | * scroll down in sidebar                                              |
| [Shift+Left]                  | * scroll left in sidebar                                              |
| [Shift+Right]                 | * scroll right in sidebar                                             |
| **Move document**             |                                                                       |
| []]                           | * next document                                                       |
| [[]                           | * previous document                                                   |
| [Ctrl+k]                      | * close current document                                              |
| [K]                           | * close all filtered documents                                        |
| **Mark position**             |                                                                       |
| [m]                           | * mark current position                                               |
| [M]                           | * remove mark at current position                                     |
| [Ctrl+Delete]                 | * remove all marks                                                    |
| [>]                           | * move to next marked position                                        |
| [<]                           | * move to previous marked position                                    |
| [*]                           | * mark all lines matching a pattern                                   |
| **Search**                    |                                                                       |
| [/]                           | * forward search mode                                                 |
| [?]                           | * backward search mode                                                |
| [n]                           | * repeat forward search                                               |
| [N]                           | * repeat backward search                                              |
| [&]                           | * filter lines by pattern                                             |
| **Change display**            |                                                                       |
| [w], [W]                      | * wrap toggle (character based)                                       |
| [Alt+w]                       | * word wrap toggle                                                    |
| [c]                           | * column mode toggle                                                  |
| [Alt+o]                       | * column width toggle                                                 |
| [Ctrl+r]                      | * column rainbow toggle                                               |
| [C]                           | * toggle alternating row highlight                                    |
| [G]                           | * line number toggle                                                  |
| [Ctrl+e]                      | * toggle plain mode (strip ANSI styles)                               |
| [Alt+f]                       | * align columns                                                       |
| [Alt+r]                       | * toggle raw output mode                                              |
| [Alt+Shift+F9]                | * ruler toggle                                                        |
| [Ctrl+Alt+u]                  | * unhighlight search results until the next search                    |
| [Ctrl+F10]                    | * status line toggle                                                  |
| [Ctrl+Alt+p]                  | * reset view mode to General                                          |
| [o]                           | * suppress style highlight by number                                  |
| **Change Display with Input** |                                                                       |
| [p], [P]                      | * view mode selection                                                 |
| [d]                           | * column delimiter string                                             |
| [H]                           | * number of header lines                                              |
| [Ctrl+s]                      | * number of skip lines                                                |
| [t]                           | * TAB width                                                           |
| [Ctrl+Alt+n]                  | * indent width for wrapped lines                                      |
| [Ctrl+Alt+m]                  | * display marker bitmask                                              |
| [.]                           | * highlight words in distinct colors                                  |
| [j]                           | * jump target (`.n`, `n%`, or `section`)                              |
| [Alt+t]                       | * select content processing mode                                      |
| [y]                           | * number of vertical header characters                                |
| [Y]                           | * number of header columns                                            |
| **Column operation**          |                                                                       |
| [F]                           | * toggle fixed header column                                          |
| [s]                           | * shrink column toggle (align mode only)                              |
| [Alt+a]                       | * right align column toggle (align mode only)                         |
| **Section operation**         |                                                                       |
| [Alt+d]                       | * section delimiter regular expression                                |
| [Ctrl+F3], [Alt+s]            | * section start position                                              |
| [Space]                       | * next section                                                        |
| [^]                           | * previous section                                                    |
| [9]                           | * last section                                                        |
| [F2]                          | * toggle follow-section mode                                          |
| [F7]                          | * number of section header lines                                      |
| [Alt+-]                       | * hide "other" section toggle                                         |
| **Close and reload**          |                                                                       |
| [Ctrl+F9], [Ctrl+Alt+s]       | * close file                                                          |
| [F5], [Ctrl+Alt+l]            | * reload file                                                         |
| [F4], [Ctrl+Alt+w]            | * toggle watch mode                                                   |
| [Ctrl+w]                      | * set watch interval                                                  |
| **Key binding when typing**   |                                                                       |
| [Alt+c]                       | * case-sensitive toggle                                               |
| [Alt+s]                       | * smart case-sensitive toggle                                         |
| [Alt+r]                       | * regular expression search toggle                                    |
| [Alt+i]                       | * incremental search toggle                                           |
| [!]                           | * toggle non-match filter                                             |
| [Up]                          | * previous candidate                                                  |
| [Down]                        | * next candidate                                                      |
| [Ctrl+c]                      | * copy to clipboard                                                   |
| [Ctrl+v]                      | * paste from clipboard                                                |

###  7.1. <a name='ctrl-key-and-corresponding-key-pairs-(commonly-treated-as-the-same-in-terminals)'></a>Ctrl key and corresponding key pairs (commonly treated as the same in terminals)

In many terminals, certain Ctrl key combinations and regular keys (such as Backspace, Tab, Enter) are treated as the same input. Here are typical examples:

| Ctrl Key | Corresponding Key |
|----------|-------------------|
| Ctrl+H   | Backspace         |
| Ctrl+I   | Tab               |
| Ctrl+M   | Enter             |
| Ctrl+J   | Line Feed         |

Depending on the terminal or application, these keys may not be distinguished and can behave identically.

*Added in v0.50.0*

However, in terminals that support the Kitty keyboard protocol (see [Kitty Keyboard Protocol](https://sw.kovidgoyal.net/kitty/keyboard-protocol/)), these keys can be distinguished and sent separately.

##  8. <a name='customize'></a>Customize

###  8.1. <a name='style-customization'></a>Style customization

You can customize the following items.

The new style must be written in General:, Style:.

It is now also possible to write it in the Mode: item.

```yaml
General:
  Style:
```

```yaml
Mode:
  markdown:
    SectionDelimiter: "^#"
    Wrap: "character"
    Style:
      SectionLine:
        Background: "blue"
```

> [!NOTE]
> `StyleOverStrike` and `StyleOverLine` must be set at the top level and cannot be specified in the `Mode` section.
>
>```config.yaml
>StyleOverStrike:
>  Bold: true
>StyleOverLine:
>  Underline: true
>```

* Header
* HeaderBorder
* LineNumber
* SearchHighlight
* ColumnHighlight
* MarkLine
* SectionLine
* SectionBorder
* MultiColorHighlight
* ColumnRainbow
* JumpTargetLine
* VerticalHeader
* VerticalHeaderBorder
* Ruler
* LeftStatus
* RightStatus
* SelectActive
* SelectCopied
* PauseLine

It is recommended to use the `Style:` format for configuration. For example:

```yaml
General:
  Style:
    Header:
      Foreground: "blue"
      Background: "white"
      Bold: true
    HeaderBorder:
      Foreground: "gray"
      Underline: true
```

For backward compatibility, the `Style*` format is still supported but will be deprecated in the future. For example:

```yaml
StyleHeader:
  Foreground: "blue"
  Background: "white"
  Bold: true
StyleHeaderBorder:
  Foreground: "gray"
  Underline: true
```

Specifies the color name for the foreground and background [colors](https://pkg.go.dev/github.com/gdamore/tcell/v2#pkg-constants).
Specify bool values for Reverse, Bold, Blink, Dim, Italic, Underline, UnderlineStyle, and UnderlineColor.

[Example]

```yaml
General:
  Style:
    Alternate:
      Background: "gray"
      Bold: true
      Underline: true
```

| item name | value | example |
|:----------|:------|:--------|
| Foreground | "color name" or "rgb" | "red" |
| Background | "color name" or "rgb" | "#2a2a2a" |
| Reverse | true/false | true |
| Bold | true/false | true |
| Blink | true/false | true |
| Dim | true/false | false |
| Italic | true/false | false |
| Underline | true/false | false |
| UnderlineStyle | 0-5 | 2 |
| UnderlineColor | "color name" or "rgb" | "red" |

Specify `MultiColorHighlight` and `ColumnRainbow` in an array.

```yaml
Style:
  MultiColorHighlight:
    - Foreground: "red"
      Reverse: true
    - Foreground: "aqua"
      Underline: true
  ColumnRainbow:
    - Foreground: "white"
      Background: "black"
    - Foreground: "aqua"
      Background: "black"
      Underline: true
    - Background: "lightsalmon"
      UnderlineStyle: 2
```

####  8.1.1. <a name='underlinestyle'></a>UnderlineStyle

UnderlineStyle is specified by a number from 0 to 5. This corresponds to the escape sequence values.

| value | description |
|:------|:------------|
| 0     | No underline|
| 1     | Single underline|
| 2     | Double underline|
| 3     | Curly underline|
| 4     | Dotted underline|
| 5     | Dashed underline|

###  8.2. <a name='customizing-the-bottom-status-line'></a>Customizing the bottom status line

You can customize the bottom status line.

The status line is displayed at the bottom of the screen and shows information such as the current file name, cursor position, and other details.
You can enable or disable the status line with the `StatusLine` option in the configuration file.

**You can also toggle the status line using the command-line option `--status-line=false` or by pressing the shortcut key (default `Ctrl+F10`) during runtime.**

```yaml
General:
  StatusLine: false
```

For example, to start ov with the status line disabled:

```sh
ov --status-line=false README.md
```

If you set `StatusLine` to false, the status line will not be displayed except when necessary (such as during search input).

You can also customize the appearance and behavior of the status line by modifying the Prompt section in the configuration file.

```yaml
General:
  StatusLine: true
  Prompt:
    Normal:
      ShowFilename: true
      InvertColor: true
      ProcessOfCount: true
      CursorType: 0
    Input:
      CursorType: 1
```

| item name | description | default |
|:----------|:------------|:--------|
| ShowFilename| Display file name | true |
| InvertColor| Display file name inverted and changed color| true |
| ProcessOfCount| Update the progress while counting the number of lines | true |
| CursorType | Cursor type (see below) | 0 |

Currently, set CursorType as a number (not all devices support this).

| CursorType | Description |
|:-----------|:------------|
| 0 | default |
| 1 | blinking block(▮) |
| 2 | steady block(▮) |
| 3 | blinking underline(_) |
| 4 | steady underline(_) |
| 5 | blinking bar(❙) |
| 6 | steady bar(❙) |

####  8.2.1. <a name='customizing-leftstatus-and-rightstatus-styles'></a>Customizing LeftStatus and RightStatus styles

You can customize the style of the left and right areas of the status line using `LeftStatus` and `RightStatus` under the `Style` section.

```yaml
General:
  Style:
    LeftStatus:
      Foreground: "yellow"
      Background: "blue"
      Bold: true
    RightStatus:
      Foreground: "white"
      Background: "gray"
      Italic: true
  Prompt:
    Normal:
      InvertColor: false  # Important: Set this to false to enable LeftStatus styles
```

> [!NOTE]
> If `InvertColor` is set to `true`, the file name and related areas will be displayed with inverted colors, and the `LeftStatus`/`RightStatus` styles will not be applied.
> To enable your custom styles, set `InvertColor: false`.

###  8.3. <a name='terminal-title'></a>Terminal title

You can configure `ov` to set the terminal title to show the currently viewed file name or a custom title. This feature is useful for keeping track of what file you're viewing when using multiple terminal windows or tabs.

The terminal title can be customized using the `--set-terminal-title` command line option or by configuring it in the `config.yaml` file.

####  8.3.1. <a name='command-line-usage'></a>Command line usage

```console
ov --set-terminal-title README.md
```

####  8.3.2. <a name='configuration-file'></a>Configuration file

```yaml
SetTerminalTitle: true
```

####  8.3.3. <a name='custom-terminal-title'></a>Custom terminal title

You can set a custom title using the `--caption` option (see [Caption](#caption) for more details):

```console
ov --set-terminal-title --caption "My Custom Title" README.md
```

This will display "My Custom Title" in the terminal title instead of the file name.

> [!NOTE]
> The terminal title will be restored to its original value when `ov` exits.
> This feature only works with terminal emulators that support ANSI escape sequences for title setting.

###  8.4. <a name='help-and-log-documentation-customization'></a>Help and log documentation customization

You can also customize the Help and Log documentation screens.
By adding `HelpDoc` and `LogDoc` entries at the same level as `General` in your configuration file, you can apply the same types of customizations as for `General`.
This allows you to individually style and configure the Help and Log screens.

```yaml
General:
  Style:
    Header:
      Background: "blue"
      Bold: true

HelpDoc:
  Style:
    Header:
      Background: "green"
      Bold: true

LogDoc:
  Style:
    Header:
      Background: "aqua"
      Bold: true
```

For example, you can set different colors or styles for the Help and Log screens as shown above.

###  8.5. <a name='key-binding-customization'></a>Key binding customization

You can customize key bindings.

The keys specified for an action replace its default keys; they are not added to
the defaults. Other actions keep their default keys. If a key is assigned to
more than one action, the key has an ambiguous action. The duplicate is
reported in the Help screen and by `--help-key`.

[Example]

```yaml
    down:
        - "Enter"
        - "Down"
        - "Ctrl+n"
    up:
        - "Up"
        - "Ctrl+p"
```

For example, to use `j` and `k` for moving down and up, also remove the default
`j` binding for the jump target action:

```yaml
KeyBind:
  down:
    - "Down"
    - "j"
  up:
    - "Up"
    - "k"
  jump_target: []
```

To disable all default key bindings and enable only the bindings specified in
the configuration file, set `DefaultKeyBind` to `disable`:

```yaml
DefaultKeyBind: "disable"
KeyBind:
  exit:
    - "q"
```

See [ov.yaml](https://github.com/noborus/ov/blob/master/ov.yaml) for more information.

> [!NOTE]
> Some keys may not work depending on the terminal.
> See also [Ctrl key and corresponding key pairs (commonly treated as the same in terminals)](#ctrl-key-and-corresponding-key-pairs-(commonly-treated-as-the-same-in-terminals)).

If the same key is assigned to different actions, the end of the key bindings shown by Help or `--help-key` includes the duplicate warning.

```help
Duplicate key bindings:
    Duplicate key [q] for exit, suspend
```

###  8.6. <a name='general-configuration'></a>General configuration

You can also customize the `General` configuration in the `config.yaml` file.

> [!NOTE]
> All `General` configuration items can also be set for each view mode under the `Mode` section.
> For example, you can specify `MultiColorWords` only for markdown mode as follows:

```yaml
Mode:
  markdown:
    MultiColorWords:
      - "ERROR"
      - "WARN"
      - "TODO"
      - "FIXME"
      - "NOTE"
```

| Name                | Description                                               | Example                         |
|---------------------|-----------------------------------------------------------|---------------------------------|
| Converter           | Converter name                                            | `Converter: "es"`               |
| Align               | Enable column alignment                                   | `Align: true`                   |
| Raw                 | Display raw escape sequences without interpretation       | `Raw: true`                     |
| Caption             | The string to display instead of the file name            | `Caption: "My Caption"`         |
| ColumnDelimiter     | Column delimiter character or regex                       | `ColumnDelimiter: ","`          |
| SectionDelimiter    | Section delimiter (can use regex)                         | `SectionDelimiter: "^#"`        |
| JumpTarget          | Specify jump target line or position                      | `JumpTarget: "10"`              |
| MultiColorWords     | Words to highlight (array)                                | `MultiColorWords: ["ERROR", "WARN"]` |
| TabWidth            | Tab stop width                                            | `TabWidth: 4`                   |
| Header              | Number of header lines to fix                             | `Header: 1`                     |
| VerticalHeader      | Number of characters to fix as vertical header            | `VerticalHeader: 4`             |
| HeaderColumn        | Number of columns to fix from the left                    | `HeaderColumn: 2`               |
| SkipLines           | Number of lines to skip                                   | `SkipLines: 1`                  |
| WatchInterval       | Watch interval (seconds)                                  | `WatchInterval: 2`              |
| MarkStyleWidth      | Width to apply the style of the marked line               | `MarkStyleWidth: 1`             |
| SectionStartPosition| Section start position                                    | `SectionStartPosition: 0`       |
| SectionHeaderNum    | Number of lines in the section header                     | `SectionHeaderNum: 3`           |
| HScrollWidth        | Horizontal scroll width (number, percent, or .int)        | `HScrollWidth: "10%"`           |
| HScrollWidthNum     | Horizontal scroll width (number)                          | `HScrollWidthNum: 10`           |
| VScrollLines        | Vertical scroll lines                                     | `VScrollLines: 2`               |
| RulerType           | Ruler type (0: none, 1: relative, 2: absolute)            | `RulerType: 1`                  |
| AlternateRows       | Alternate row styling                                     | `AlternateRows: true`           |
| ColumnMode          | Enable column mode                                        | `ColumnMode: true`              |
| ColumnWidth         | Enable column width detection mode                        | `ColumnWidth: true`             |
| ColumnRainbow       | Enable rainbow coloring for columns                       | `ColumnRainbow: true`           |
| LineNumMode         | Display line numbers                                      | `LineNumMode: true`             |
| Wrap                | Line wrapping mode (character, word, none)                | `Wrap: "character"`             |
| BreakIndent         | Indentation for wrapped lines                             | `BreakIndent: "L+2"`            |
| SignMode            | Display markers (default 0; 1=↳, 2=↵, 4=…)               | `SignMode: 3`                    |
| BreakSign            | Marker at the start of a wrapped line                     | `BreakSign: "↳"`                |
| ContinueSign         | Marker on a line that continues                           | `ContinueSign: "↵"`              |
| TruncSign            | Marker for truncated lines                                | `TruncSign: "…"`                |
| FollowMode          | Enable follow mode                                        | `FollowMode: true`              |
| FollowAll           | Enable follow mode for all documents                      | `FollowAll: true`               |
| FollowSection       | Enable section-based follow mode                          | `FollowSection: true`           |
| FollowName          | Follow files by name                                      | `FollowName: true`              |
| PlainMode           | Enable plain (no decoration) mode                         | `PlainMode: true`               |
| SectionHeader       | Display section header                                    | `SectionHeader: true`           |
| HideOtherSection    | Hide other sections                                       | `HideOtherSection: true`        |
| StatusLine          | Display status line at the bottom                         | `StatusLine: true`              |
| Prompt              | Customize the bottom prompt                               | see [Customizing the bottom status line](#customizing-the-bottom-status-line) |

##  9. <a name='vs'></a>VS

The following software can be used instead. If you are not satisfied with `ov`, you should try it.

* [less](https://github.com/gwsw/less)
  * `less` is versatile, feature-rich, and the de facto standard for pagers.
* [most](https://www.jedsoft.org/most/)
  * `most` is a general-purpose pager with split-window capabilities.
* [pspg](https://github.com/okbob/pspg)
  * `pspg` is a pager suitable for output of psql etc.
* [moor](https://github.com/walles/moor)
  * `Moor` is a pager. It's designed to just do the right thing without any configuration.
* [slit](https://github.com/tigrawap/slit)
  * `slit` is a pager suitable for viewing logs.
* [lnav](https://lnav.org/)
  * `lnav` analyzes logs and can be used as a viewer.
* [peep](https://github.com/ryochack/peep)
  * `peep` is a pager that can work in a small pane.
* [glimpse](https://github.com/araaha/glimpse)
  * `glimpse` is a pager, like less. It stays responsive on large files and streams with a vim-like interface.

##  10. <a name='work-together'></a>Work together

The following are not actually pagers and do not conflict and can work together.

* [bat](https://github.com/sharkdp/bat)
  * `bat` is an alternative to cat. It supports a lot of highlighting and automatically calls the pager.
* [delta](https://github.com/dandavison/delta)
  * `delta` processes the diff for easy viewing and displays it. Call the pager automatically.

Please look at the [documentation portal](https://noborus.github.io/ov/index.html) to configure them.

##  11. <a name='contributing'></a>Contributing

We welcome contributions to this project! Here are some ways you can contribute:

1. Submit bugs and feature requests in the issue tracker.
2. Review and test open pull requests.
3. Improve or translate the documentation.
4. Write code to fix bugs or add new features.

Before contributing, please read our [Code of Conduct](CODE_OF_CONDUCT.md). We expect all contributors to follow these guidelines to ensure a welcoming and friendly environment for everyone.

To start contributing:

1. Fork the repository.
2. Create a new branch for your changes.
3. Make your changes in your branch.
4. Submit a pull request with your changes.

We will review your pull request as soon as possible. Thank you for your contribution!
