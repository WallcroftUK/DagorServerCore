# Emulation research checklist

This checklist records safe, file-level reconnaissance only. It does not identify or recommend ways to redirect official service traffic, bypass TLS or authentication, patch integrity checks, or evade anti-cheat. Use an authorized development build, SDK, or service interface for emulator work.

| File / component path | What it controls or indicates | Safe next step |
| --- | --- | --- |
| `config.blk` (copied to `.work/game_copies/config.blk`) | User graphics, language, launcher, and local `yunetwork` circuit selection. It contains a production circuit label, not a readable service endpoint map. | Use only documented client settings; record configuration changes in a separate test profile. |
| `yupmaster.blk` (copied to `.work/game_copies/yupmaster.blk`) | Launcher/update fallback host configuration. | Treat as launcher metadata; use official launcher configuration and supported deployment interfaces. |
| `cache/pubcfg/production/network.blk` (copied under `.work/game_copies/`) | Production network configuration payload. The file is packed/binary and did not reveal readable endpoint values through text inspection. | Obtain a documented development configuration from the service owner rather than altering the production payload. |
| `game.vromfs.bin`, `char.vromfs.bin`, `lang_extra.vromfs.bin`, `webUi.vromfs.bin`, `wwdata.vromfs.bin`, `cache/binary.2.63.0/regional.vromfs.bin` (copies under `.work/game_copies/`) | Client data archives; their filenames and sizes alone do not identify service behavior. | Keep archive analysis to permitted format/documentation research; do not use it to bypass client access controls. |
| `win64/aces.exe`, `win64/aces-min-cpu.exe`, `win64/*.dll` | Client executables and runtime dependencies. Version metadata reports `2.63.0.15`. | Use vendor documentation or a sanctioned test client for supported networking and launch options. No binaries were copied or modified. |
| `win64/` anti-cheat components and root `aces_BE.exe` | Installed BattlEye-related components; their presence does not establish exact enforcement behavior. | Use official offline/test modes if available; do not disable or evade integrity/anti-cheat controls. |
| `wt_firewall.vdf`, `wt_win_install.vdf` (copies under `.work/game_copies/`) | Steam firewall application entries and install-time Easy Anti-Cheat setup metadata. | Read as packaging metadata only; do not alter install scripts or security components. |
| `content/warthunder.blk` and `content/*.ver` (selected copies under `.work/game_copies/`) | Content manifest/config data and package version markers. | Inspect as local content metadata; it is not evidence of an authorized server API. |

## Not established

No conclusions were drawn about TLS certificate stores or pinning, authentication tokens, client launch flags, environment variables, serialization formats, or server-side protocol details. Those require code-level analysis aimed at defeating access or integrity controls, so they are outside this checklist.
