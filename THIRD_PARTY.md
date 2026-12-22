# Third-party dictionaries

notat's spellchecker has these dictionaries built in. They are unchanged apart from being compressed, and `scripts/dictionaries.sh` fetches them.

| Dictionary | By | Licence | Source |
|---|---|---|---|
| Danish (`da_DK`) | [Stavekontrolden](http://www.stavekontrolden.dk), Foreningen for frit tilgængelige sprogværktøjer | MPL 1.1 (also offered under GPL 2.0 and LGPL 2.1) | [LibreOffice/dictionaries](https://github.com/LibreOffice/dictionaries/tree/79195b017e6d70151337856c59e7d13d311d6630/da_DK), and `internal/spell/dict/` in [notat's repository](https://github.com/SimonFrom/notat) |
| US and British English (`en_US`, `en_GB-ise`) | SCOWL, Kevin Atkinson and others | SCOWL's own permissive licence, and BSD | [en-wl/wordlist](https://github.com/en-wl/wordlist/releases/tag/rel-2026.02.25) |

The full licence texts are `LICENSE-da_DK.txt` and `LICENSE-en.txt`, in `internal/spell/dict/` in the repository and in `licenses/` in a release.
