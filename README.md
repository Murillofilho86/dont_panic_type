# Don't panic type!

A local typing trainer for English on Arch-based Linux, shipped as one Go binary with an embedded web UI.

![Typing an interview answer, with the next key and finger lit on the virtual keyboard](docs/images/practice.png)

- [User manual](docs/MANUAL.md): how to use each screen, with pictures
- [SPEC.md](SPEC.md): product, architecture and design
- [Backlog](docs/BACKLOG.md): what comes next, and why

## Requirements

- Go 1.25 or newer (required by the Anthropic Go SDK)
- Node.js, only to run the JavaScript tests
- A key for an LLM, only to generate text: see [Choosing the LLM](#choosing-the-llm). Built-in and pasted text work without it.
- Google Chrome, only to hear a text with **Listen**. Everything else works in any browser.

## Choosing the LLM

Only generated text needs an LLM. The app reads one key when it starts, and the format of the key says which provider it belongs to:

| Provider | `LLM_PROVIDER` | Key | Default model |
|---|---|---|---|
| Claude, through the official [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) | `anthropic` | starts with `sk-ant-` | `claude-opus-5-5` |
| [OpenRouter](https://openrouter.ai) | `openrouter` | starts with `sk-or-` | `openrouter/free`, which picks a free model |
| [OpenCode Zen](https://opencode.ai) | `opencode` | any other key | `kimi-k2` |
| Any API that speaks the OpenAI chat completions protocol, such as a local server | `openai` | any | none: set `LLM_BASE_URL` and `LLM_MODEL` |

`make run` reads the variables from a file named `.env` in the project directory:

```sh
LLM_API_KEY=your-key
LLM_MODEL=vendor/model      # optional
```

OpenCode Zen needs only its key. Another compatible API, such as a server on your own computer, also needs its name, address and model:

```sh
# OpenCode Zen
LLM_API_KEY=your-opencode-key
```

```sh
# A local server with an OpenAI-compatible API
LLM_PROVIDER=openai
LLM_BASE_URL=http://localhost:11434/v1
LLM_MODEL=the-model-it-serves
LLM_API_KEY=anything        # sent as it is; the app needs one even if the server does not
```

| Variable | Meaning |
|---|---|
| `LLM_API_KEY` | The key. The only one most people need. |
| `LLM_MODEL` | The model, instead of the default. The `-model` flag wins over it. |
| `LLM_PROVIDER` | Names the provider, whatever the key looks like. Required for `openai`. |
| `LLM_BASE_URL` | Another API address. The key and every prompt go there. |

Without `LLM_API_KEY`, the first of `ANTHROPIC_API_KEY`, `OPENCODE_API_KEY` and `OPENROUTER_API_KEY` that is set chooses the provider. With no key at all, the app uses Claude with the profile of `ant auth login`, and `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_PROFILE` and `ANTHROPIC_BASE_URL` work as usual for the SDK.

The app never asks for, stores or prints a key. Restart it after changing one. `.env` is ignored by git: never commit a key, and keep the file private with `chmod 600 .env`.

## Build and install

`make build` needs only Go 1.25 or newer, and internet the first time to download the SDK. No C compiler and no Node.js: the build is `CGO_ENABLED=0`, and the web UI and fonts are embedded. The result, `bin/dont-panic-type`, is one static binary. Copy that file alone to another Linux machine of the same architecture (`GOARCH=arm64 make build` for ARM); it needs no libraries. `xdg-open` opens the browser at start-up; without it, or with `-no-open`, open the address the app prints.

`make install` puts the binary in `~/.local/bin`, an icon and a launcher entry for the app menu in `~/.local/share`. `make uninstall` removes them. `PREFIX=/usr/local` (as root) installs for every user.

The launcher does not read `.env`: set `LLM_API_KEY` (or another key variable) in the environment of your session, for example in `~/.config/uwsm/env` on Omarchy, and log in again. Without a key the app opens, but cannot generate text.

## Usage

```sh
make build   # static binary in bin/dont-panic-type
make install # build and install for your user: ~/.local/bin, launcher entry and icon (PREFIX=... to change; make uninstall removes them)
make run     # build, start and open the browser; reads LLM_* variables from .env, if there is one
make test    # Go tests, go vet and JavaScript tests
make e2e     # end-to-end tests
make screenshots  # take the pictures of the manual again, with invented data
```

Flags:

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:7777` | Loopback address (`127.0.0.1` or `localhost`); a random port is used if busy |
| `-model` | `LLM_MODEL`, or the default of the provider | Model id used to generate text |
| `-no-open` | false | Do not open the browser |

## Generated text and privacy

Each generation is one request to the LLM provider, without tools, and is stopped after 3 minutes or when the page gives up on it. Every generated practice text is saved to the library.

- **Interview answers and suggested questions send your résumé to the LLM provider** you [chose](#choosing-the-llm). The Interview panel names who receives it. Remove your phone, address and ID numbers from it. How long requests are kept depends on the terms of that provider.
- OpenRouter passes each request on to a company that runs the model, and some of them keep prompts or train on them. The [privacy settings](https://openrouter.ai/settings/privacy) of your account say whether that is allowed, separately for free and paid models. Check them before you send a résumé to a free model.
- **Suggest key points sends the text** in Review, which may be an answer made from your résumé, to the LLM provider. It sends nothing else, and only when you click it. You can also write the points yourself.
- Every other request, except the instructor comment, also sends the context, if you write one.
- Free and topic passages send the level and the topic. Code practice sends the level and the programming language. A generated drill sends the level, the keys you miss most with a percentage, and the words with most errors, never the text. The instructor comment sends typing metrics, including the keys and words with most errors, never the résumé or the text.
- **Listen sends the practice text to Google**, which may be an answer made from your résumé: Chrome's English voices are online. It sends nothing else, and only when you click it. The screen says so next to the button.
- What you type in your own words, in the Key points and Question only stages, is not saved or sent anywhere. Nothing is recorded when you say an answer aloud.
- The app does not write the résumé or generated text to any log.
- If `LLM_BASE_URL` or, for Claude, `ANTHROPIC_BASE_URL` is set, requests and credentials go to that address instead.
- With `claude-opus-5-5`, `claude-opus-5`, `claude-sonnet-5-5`, `claude-fable-5-1` and `claude-fable-5-2`, a request that the model refuses may be retried by the API on another Claude model.

## Data

Everything is stored in `$XDG_DATA_HOME/dont-panic-type/data.json` (fallback `~/.local/share`). If that file is corrupt, the app stops and leaves it untouched. Copy it before you go back to an older version of the app, which would drop the fields it does not know.

## Fonts

The fonts in `web/fonts/` are embedded in the binary. They come from Google Fonts under the SIL Open Font License; each license sits next to them. To download them again:

```sh
./scripts/fetch-fonts.sh && make build
```
