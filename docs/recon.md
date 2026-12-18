# Client reconnaissance notes

## Scope

The War Thunder installation at `H:\War Thunder` was treated as read-only. Only selected files smaller than 2 MiB were copied to `.work/game_copies/`; no client executable, DLL, level data, or large asset archive was copied. The game client reports version `2.63.0.15` in the version metadata for both `win64/aces.exe` and `win64/aces-min-cpu.exe`.

## Relevant layout

- Root: launcher, `config.blk`, several VROMFS archives, and platform-specific directories.
- `win64/`: 64-bit `aces.exe`, `aces-min-cpu.exe`, client DLLs, browser components, and anti-cheat components.
- `win32/`: 32-bit client, DLLs, and browser components.
- `content/`: package marker/version files and `warthunder.blk`.
- `cache/binary.2.63.0/`: cached VROMFS archives, including `regional.vromfs.bin`.
- `cache/pubcfg/production/`: a `network.blk` file. Its contents are binary/packed rather than directly readable text, despite the `.blk` extension.
- `yupmaster.blk`: small launcher/update configuration containing fallback host entries.
- `wt_firewall.vdf` and `wt_win_install.vdf`: Steam firewall and install-script metadata.

## Local copies

The selected copies are under `.work/game_copies/`: `config.blk`, small VROMFS archives, launcher metadata, content markers, and the production `network.blk`. These are ignored by Git. Large executables and asset archives were not copied.

## Limits

This inventory does not establish client authentication flows, TLS verification behavior, protocol framing, or anti-cheat/integrity enforcement. Those would require reverse engineering executable code or developing ways around access controls. This repository's notes are limited to file layout, version metadata, and readable local configuration.
